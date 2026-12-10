package broker

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dotfox.dev/secret-broker/internal/audit"
	"dotfox.dev/secret-broker/internal/backend"
	"dotfox.dev/secret-broker/internal/peer"
	"dotfox.dev/secret-broker/internal/policy"
	"dotfox.dev/secret-broker/internal/proto"
)

// Значения в тестах сравниваем по HMAC — как и в e2e: само значение нигде не печатается.
func mac(v string) string {
	m := hmac.New(sha256.New, []byte("test"))
	m.Write([]byte(v))
	return string(m.Sum(nil))
}

type fakeBackend struct {
	state string
	vals  map[string]string
}

func (f *fakeBackend) Info() backend.Info {
	return backend.Info{Name: "Test Vault", Icon: "test-vault", Unlock: map[string]string{"ru": "открой Test Vault"}}
}
func (f *fakeBackend) Status(context.Context) backend.Status {
	return backend.Status{State: f.state}
}

// testvault — драйвер-заглушка для схемы tv:// (в тестах его подменяет fakeBackend): ядро не должно
// знать ни одного настоящего менеджера.
func init() {
	backend.Register("testvault", backend.Driver{Scheme: "tv", Info: backend.Info{Name: "Test Vault"},
		New: func(info backend.Info, _ func(any) error) (backend.Backend, error) {
			return &fakeBackend{state: "locked"}, nil
		}})
}
func (f *fakeBackend) Get(_ context.Context, target, field string) (string, error) {
	if f.state != "unlocked" {
		return "", backend.ErrLocked
	}
	if field == "totp" && f.vals["premium"] == "" {
		return "", fmt.Errorf("%w: для кода нужен тариф с кодами", backend.ErrFieldUnavailable)
	}
	v, ok := f.vals[target+"/"+field]
	if !ok {
		return "", backend.ErrNotFound
	}
	return v, nil
}

// fakeUI запоминает, что показывали (и с каким ключом окна), и сразу «нажимает» заданную кнопку.
type fakeUI struct {
	mu     sync.Mutex
	shown  []string
	tokens []string
	quiet  []bool
	closed int
	answer func(id, token string)
}

func (u *fakeUI) Show(id, token string, quiet bool) error {
	u.mu.Lock()
	u.shown = append(u.shown, id)
	u.tokens = append(u.tokens, token)
	u.quiet = append(u.quiet, quiet)
	a := u.answer
	u.mu.Unlock()
	if a != nil {
		go a(id, token)
	}
	return nil
}
func (u *fakeUI) Close() { u.mu.Lock(); u.closed++; u.mu.Unlock() }
func (u *fakeUI) count() (int, int) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.shown), u.closed
}
func (u *fakeUI) last() (id, token string, quiet bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	n := len(u.shown) - 1
	if n < 0 {
		return "", "", false
	}
	return u.shown[n], u.tokens[n], u.quiet[n]
}

const pol = `
[backends.testvault]

[backends.selftest]
name = "Самопроверка"
icon = "sb-selftest"
unlock = { ru = "открой самопроверку", en = "open the self-test" }
%SELFTEST%

[defaults]
action = "ask"
grant_ttl = "15m"
grant_max = "12h"
timeout = "%TIMEOUT%"
locked_wait = "%LOCKED%"

[[requesters]]
name = "test-agent"
title = "Test agent"
kind = "agent"
exe = ["%EXE%"]

[[rules]]
requesters = ["*"]
items = ["label:never-agents"]
action = "deny"

[[rules]]
requesters = ["*"]
items = ["sb-selftest"]
action = "allow"
allow_stdout = true
`

const items = `
[items.mihomo-api]
ref = "tv://mihomo-api"
fields = ["password"]

[items.keycloak-corp]
ref = "tv://keycloak-corp"
fields = ["username", "password", "totp"]

[items.bank]
ref = "tv://bank"
labels = ["never-agents"]

[items.sb-selftest]
ref = "selftest://"

[items.sb-selftest-ask]
ref = "selftest://"
`

type env struct {
	srv     *Server
	ui      *fakeUI
	bw      *fakeBackend
	cfg     *policy.Config
	sock    string
	dir     string
	locked  atomic.Bool
	focused atomic.Bool
}

func setup(t *testing.T, timeout string, lockedWait ...string) *env {
	t.Helper()
	dir := t.TempDir()
	exe, _ := os.Executable()
	// клиент в тестах — сам тестовый бинарник (он и есть «sb»), а «агент» — его родитель (go test)
	parent, _ := os.Readlink(fmt.Sprintf("/proc/%d/exe", os.Getppid()))
	lw := "30m"
	if len(lockedWait) > 0 {
		lw = lockedWait[0]
	}
	st := ""
	if len(lockedWait) > 1 {
		st = lockedWait[1] // дополнительные ключи [backends.selftest]
	}
	p := strings.NewReplacer("%EXE%", parent, "%TIMEOUT%", timeout, "%LOCKED%", lw, "%SELFTEST%", st).Replace(pol)
	os.WriteFile(filepath.Join(dir, "policy.toml"), []byte(p), 0o600)
	os.WriteFile(filepath.Join(dir, "items.toml"), []byte(items), 0o600)
	lg, err := audit.Open(filepath.Join(dir, "state", "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	bw := &fakeBackend{state: "unlocked", vals: map[string]string{
		"mihomo-api/password": "mihomo-NOT-REAL", "keycloak-corp/password": "kc-NOT-REAL", "keycloak-corp/totp": "123456",
		"keycloak-corp/username": "kc-user",
	}}
	ui := &fakeUI{}
	e := &env{ui: ui, bw: bw, dir: dir}
	e.focused.Store(true)
	s := &Server{
		CfgDir: dir, Home: "/home/x", ProcRoot: "/proc", SelfExe: exe, Audit: lg, UI: ui,
		Backends: map[string]backend.Backend{"tv": bw}, // selftest — из policy.toml, как на машине
		Tick:     10 * time.Millisecond,
		Locked:   e.locked.Load,
		Focused:  func(*policy.Config, []peer.Process) bool { return e.focused.Load() },
	}
	cfg, err := policy.Load(dir, "/home/x")
	if err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(dir, "run", "sock")
	l, err := Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go s.Serve(l)
	e.srv, e.cfg, e.sock = s, cfg, sock
	return e
}

func (e *env) get(t *testing.T, delivery string, refs ...string) *proto.Response {
	t.Helper()
	r, err := proto.Call(e.sock, proto.Request{Op: proto.OpGet, Refs: refs, Delivery: delivery, Command: []string{"true"}}, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (e *env) decide(dec string) func(string, string) {
	return func(id, token string) {
		// так отвечает окно; проверку «ответчик — потомок noctalia» тестирует TestApproverIdentity
		e.srv.approver(e.cfg, proto.Request{Op: proto.OpDecide, ID: id, Decision: dec, Token: token})
	}
}

// getAsync — запрос в фоне (как агент, который ждёт окна).
func (e *env) getAsync(t *testing.T, refs ...string) chan *proto.Response {
	ch := make(chan *proto.Response, 1)
	go func() {
		r, err := proto.Call(e.sock, proto.Request{Op: proto.OpGet, Refs: refs, Delivery: "env", Command: []string{"true"}}, 30*time.Second)
		if err != nil {
			r = &proto.Response{Error: err.Error()}
		}
		ch <- r
	}()
	return ch
}

// waitShown ждёт n-го показа окна.
func (e *env) waitShown(t *testing.T, n int) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if got, _ := e.ui.count(); got >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	got, _ := e.ui.count()
	t.Fatalf("window shown %d times, want %d", got, n)
}

func TestAllowByPolicyNoPrompt(t *testing.T) {
	e := setup(t, "60s")
	r := e.get(t, "stdout", "sb://sb-selftest/password")
	if !r.OK || mac(r.Values["sb://sb-selftest/password"]) != mac(backend.SelftestValue) {
		t.Fatalf("selftest: %+v", r.Error)
	}
	if n, _ := e.ui.count(); n != 0 {
		t.Fatal("allow must not prompt")
	}
}

func TestAskAllowOnce(t *testing.T) {
	e := setup(t, "60s")
	e.ui.answer = e.decide(proto.AllowOnce)
	r := e.get(t, "env", "sb://keycloak-corp/password", "sb://mihomo-api/password")
	if !r.OK || mac(r.Values["sb://keycloak-corp/password"]) != mac("kc-NOT-REAL") || mac(r.Values["sb://mihomo-api/password"]) != mac("mihomo-NOT-REAL") {
		t.Fatalf("allow once: %+v %s", r.Error, r.Message)
	}
	// один запрос с двумя записями — одно окно
	if n, _ := e.ui.count(); n != 1 {
		t.Fatalf("shown %d times", n)
	}
	// allow_once не оставляет гранта: второй раз снова окно
	e.get(t, "env", "sb://mihomo-api/password")
	if n, _ := e.ui.count(); n != 2 {
		t.Fatalf("allow_once left a grant (shown %d)", n)
	}
}

func TestAllowTTLGrant(t *testing.T) {
	e := setup(t, "60s")
	e.ui.answer = e.decide(proto.AllowTTL)
	if r := e.get(t, "env", "sb://mihomo-api/password"); !r.OK {
		t.Fatal(r.Error)
	}
	e.ui.answer = e.decide(proto.Deny) // если спросит ещё раз — откажем, и тест упадёт
	if r := e.get(t, "env", "sb://mihomo-api/password"); !r.OK {
		t.Fatalf("grant not used: %s", r.Error)
	}
	// грант — на запись × поле × способ: stdout или другое поле снова спрашивают
	if r := e.get(t, "env", "sb://keycloak-corp/password"); r.OK || r.Error != "denied" {
		t.Fatalf("other item must prompt: %+v", r)
	}
	// время гранта вышло
	e.srv.Now = func() time.Time { return time.Now().Add(16 * time.Minute) }
	if r := e.get(t, "env", "sb://mihomo-api/password"); r.OK {
		t.Fatal("expired grant used")
	}
	if n, _ := e.ui.count(); n != 3 {
		t.Fatalf("shown %d, want 3", n)
	}
}

func TestDenyAndTimeout(t *testing.T) {
	e := setup(t, "1s")
	// deny-лист: без окна
	if r := e.get(t, "env", "sb://bank/password"); r.OK || r.Error != "denied" {
		t.Fatalf("bank: %+v", r)
	}
	// stdout без allow_stdout
	if r := e.get(t, "stdout", "sb://mihomo-api/password"); r.OK || r.Error != "stdout_not_allowed" {
		t.Fatalf("stdout: %+v", r)
	}
	// поле не из списка
	if r := e.get(t, "env", "sb://mihomo-api/totp"); r.OK || r.Error != "field_not_allowed" {
		t.Fatalf("field: %+v", r)
	}
	if r := e.get(t, "env", "sb://nope/password"); r.OK || r.Error != "unknown_item" {
		t.Fatalf("unknown: %+v", r)
	}
	if n, _ := e.ui.count(); n != 0 {
		t.Fatal("policy denials must not prompt")
	}
	// никто не ответил → timeout, окно закрыто
	start := time.Now()
	if r := e.get(t, "env", "sb://mihomo-api/password"); r.OK || r.Error != "timeout" {
		t.Fatalf("timeout: %+v", r)
	}
	if time.Since(start) < time.Second {
		t.Fatal("returned before timeout")
	}
	if n, c := e.ui.count(); n != 1 || c != 1 {
		t.Fatalf("shown %d closed %d", n, c)
	}
	// пользователь нажал «Отклонить»
	e.ui.answer = e.decide(proto.Deny)
	if r := e.get(t, "env", "sb://mihomo-api/password"); r.OK || r.Error != "denied" {
		t.Fatalf("deny: %+v", r)
	}
}

// Нет ответа — одно уведомление на окно (даже если окна ждали несколько клиентов); отказ человеком,
// уход клиента — без уведомления.
func TestTimeoutNotifiesOnce(t *testing.T) {
	e := setup(t, "1s")
	var mu sync.Mutex
	var got []Summary
	e.srv.Expired = func(_ *policy.Config, s Summary) { mu.Lock(); got = append(got, s); mu.Unlock() }
	a, b := e.getAsync(t, "sb://mihomo-api/password"), e.getAsync(t, "sb://mihomo-api/password")
	for _, ch := range []chan *proto.Response{a, b} {
		if r := <-ch; r.OK || r.Error != "timeout" {
			t.Fatalf("timeout: %+v", r)
		}
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if len(got) != 1 || len(got[0].Items) != 1 || got[0].Items[0].Item != "mihomo-api" || got[0].Who.Name != "test-agent" {
		t.Fatalf("expired notifications: %+v", got)
	}
	mu.Unlock()
	e.ui.answer = e.decide(proto.Deny)
	if r := e.get(t, "env", "sb://mihomo-api/password"); r.Error != "denied" {
		t.Fatalf("deny: %+v", r)
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 {
		t.Fatalf("deny must not notify: %d", len(got))
	}
}

// Команда в окне — как её набрали бы в шелле: аргументы с пробелами и спецсимволами в кавычках.
func TestShellJoin(t *testing.T) {
	cases := map[string][]string{
		`sh -c 'test -n "$P" && echo ok-1'`:  {"sh", "-c", `test -n "$P" && echo ok-1`},
		`kubectl logs web-7f9c -n shop`:      {"kubectl", "logs", "web-7f9c", "-n", "shop"},
		`echo 'it'\''s' ''`:                  {"echo", "it's", ""},
		`git commit -m 'a b' --author=x@y.z`: {"git", "commit", "-m", "a b", "--author=x@y.z"},
	}
	for want, argv := range cases {
		if got := shellJoin(argv); got != want {
			t.Errorf("shellJoin(%q) = %s, want %s", argv, got, want)
		}
	}
}

// Имя, значок и «как открыть» приходят от бэкенда записи — в окно, в sb status, в ошибку «сейф закрыт» и
// в уведомление. Проверяем на selftest: если бы где-то было зашито имя менеджера, тест бы это показал.
func TestBackendInfoIsGeneric(t *testing.T) {
	e := setup(t, "1s")
	var mu sync.Mutex
	var expired []Summary
	e.srv.Expired = func(_ *policy.Config, s Summary) { mu.Lock(); expired = append(expired, s); mu.Unlock() }
	got := make(chan Summary, 1)
	e.ui.answer = func(id, token string) {
		var s Summary
		json.Unmarshal(e.srv.approver(e.cfg, proto.Request{Op: proto.OpShow, ID: id}).Summary, &s)
		got <- s
	}
	if r := e.get(t, "env", "sb://sb-selftest-ask/password"); r.Error != "timeout" {
		t.Fatalf("want timeout: %+v", r)
	}
	s := <-got
	if len(s.Items) != 1 || s.Items[0].Backend != "Самопроверка" || s.Items[0].BackendIcon != "sb-selftest" {
		t.Fatalf("window summary: %+v", s.Items)
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	if len(expired) != 1 || expired[0].Items[0].BackendIcon != "sb-selftest" {
		t.Fatalf("notification summary: %+v", expired)
	}
	mu.Unlock()
	var st statusInfo
	json.Unmarshal(e.srv.status(e.cfg).Status, &st)
	found := false
	for _, b := range st.Backends {
		found = found || (b.Name == "Самопроверка" && b.Icon == "sb-selftest" && b.State == "ok")
	}
	if !found {
		t.Fatalf("sb status: %+v", st.Backends)
	}

	// тот же selftest «закрыт» — ошибка несёт его имя и подсказку из policy.toml, окна нет
	lk := setup(t, "60s", "30m", "locked = true")
	r := lk.get(t, "env", "sb://sb-selftest-ask/password")
	if r.Error != "vault_locked" || r.Backend == nil || r.Backend.Name != "Самопроверка" ||
		r.Backend.Icon != "sb-selftest" || r.Backend.Unlock["ru"] != "открой самопроверку" {
		t.Fatalf("locked: %+v %+v", r, r.Backend)
	}
	if n, _ := lk.ui.count(); n != 0 {
		t.Fatal("locked vault must not prompt")
	}
}

func TestBackendStates(t *testing.T) {
	e := setup(t, "60s")
	e.ui.answer = e.decide(proto.AllowOnce)
	// поле, которое менеджер не отдаёт (код без нужного тарифа) — понятная ошибка, причина от драйвера
	if r := e.get(t, "env", "sb://keycloak-corp/totp"); r.OK || r.Error != "field_unavailable" ||
		!strings.Contains(r.Message, "тариф") || r.Backend == nil || r.Backend.Name != "Test Vault" {
		t.Fatalf("field unavailable: %+v", r)
	}
	e.bw.vals["premium"] = "yes"
	if r := e.get(t, "env", "sb://keycloak-corp/totp"); !r.OK || mac(r.Values["sb://keycloak-corp/totp"]) != mac("123456") {
		t.Fatalf("totp: %+v", r)
	}
	// сейф закрыт: отказ сразу, окно не показываем
	n0, _ := e.ui.count()
	e.bw.state = "locked"
	if r := e.get(t, "env", "sb://mihomo-api/password"); r.OK || r.Error != "vault_locked" {
		t.Fatalf("locked: %+v", r)
	}
	if n, _ := e.ui.count(); n != n0 {
		t.Fatal("locked vault must not prompt")
	}
}

func TestAuditHasNoValues(t *testing.T) {
	e := setup(t, "60s")
	e.ui.answer = e.decide(proto.AllowOnce)
	e.get(t, "env", "sb://mihomo-api/password")
	e.get(t, "stdout", "sb://sb-selftest/password")
	raw, err := os.ReadFile(filepath.Join(e.dir, "state", "audit.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"mihomo-NOT-REAL", backend.SelftestValue} {
		if strings.Contains(string(raw), v) {
			t.Fatalf("audit contains a value")
		}
	}
	es, _ := audit.Tail(filepath.Join(e.dir, "state", "audit.jsonl"), 10)
	if len(es) != 2 || es[0].Decision != "allow_once" || es[0].Requester != "test-agent" || es[1].Decision != "allow_policy" {
		t.Fatalf("audit entries: %+v", es)
	}
	fi, _ := os.Stat(filepath.Join(e.dir, "state", "audit.jsonl"))
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("audit mode %v", fi.Mode())
	}
}

func TestSocketPerms(t *testing.T) {
	e := setup(t, "60s")
	fi, _ := os.Stat(filepath.Dir(e.sock))
	si, _ := os.Stat(e.sock)
	if fi.Mode().Perm() != 0o700 || si.Mode().Perm() != 0o600 {
		t.Fatalf("dir %v sock %v", fi.Mode(), si.Mode())
	}
	if _, err := Listen(e.sock); err == nil {
		t.Fatal("second daemon must refuse")
	}
}

func TestApproverIdentity(t *testing.T) {
	e := setup(t, "60s")
	// тестовый процесс — не потомок noctalia
	r, err := proto.Call(e.sock, proto.Request{Op: proto.OpDecide, ID: "x", Decision: proto.AllowOnce}, 5*time.Second)
	if err != nil || r.OK || r.Error != "not_approver" {
		t.Fatalf("approver check: %+v %v", r, err)
	}
	// клиент — не sb
	e.srv.SelfExe = "/usr/local/bin/sb"
	r, _ = proto.Call(e.sock, proto.Request{Op: proto.OpStatus}, 5*time.Second)
	if r.OK || r.Error != "unverified_client" {
		t.Fatalf("unverified: %+v", r)
	}
}

func TestSummaryAndQueue(t *testing.T) {
	e := setup(t, "60s")
	got := make(chan Summary, 2)
	e.ui.answer = func(id, token string) {
		resp := e.srv.approver(e.cfg, proto.Request{Op: proto.OpShow, ID: id})
		var s Summary
		json.Unmarshal(resp.Summary, &s)
		got <- s
		e.srv.approver(e.cfg, proto.Request{Op: proto.OpDecide, ID: id, Decision: proto.AllowOnce, Token: token})
	}
	r, _ := proto.Call(e.sock, proto.Request{Op: proto.OpGet, Delivery: "env", Reason: "login to cluster",
		Refs: []string{"sb://keycloak-corp/password", "sb://keycloak-corp/username"}, Command: []string{"kc-login", "--prod"}}, 30*time.Second)
	if !r.OK {
		t.Fatal(r.Error)
	}
	s := <-got
	if s.Who.Name != "test-agent" || s.Who.Title != "Test agent" || len(s.Items) != 1 || len(s.Items[0].Fields) != 2 ||
		s.Command != "kc-login --prod" || s.Reason != "login to cluster" || s.GrantTTL != 900 || s.ExpiresIn < 55 || s.Delivery != "env" ||
		s.CommandName != "kc-login" || s.Coalesced != 1 || s.Quiet {
		t.Fatalf("summary: %+v", s)
	}
	b, _ := json.Marshal(s)
	if strings.Contains(string(b), "kc-NOT-REAL") {
		t.Fatal("summary leaks a value")
	}
}

func TestDecisionNeedsWindowToken(t *testing.T) {
	e := setup(t, "60s")
	res := e.getAsync(t, "sb://mihomo-api/password")
	e.waitShown(t, 1)
	id, token, _ := e.ui.last()
	for _, bad := range []string{"", "0000", token + "x"} {
		r := e.srv.approver(e.cfg, proto.Request{Op: proto.OpDecide, ID: id, Decision: proto.AllowOnce, Token: bad})
		if r.OK || r.Error != "bad_token" {
			t.Fatalf("token %q: %+v", bad, r)
		}
	}
	if r := e.srv.approver(e.cfg, proto.Request{Op: proto.OpDecide, ID: id, Decision: proto.AllowOnce, Token: token}); !r.OK {
		t.Fatalf("right token: %+v", r)
	}
	if r := <-res; !r.OK {
		t.Fatalf("request: %+v", r)
	}
	// ключ одноразовый: запрос решён — второй раз тем же ключом нельзя
	if r := e.srv.approver(e.cfg, proto.Request{Op: proto.OpDecide, ID: id, Decision: proto.Deny, Token: token}); r.OK {
		t.Fatal("token reused")
	}
}

func TestDuplicateRequestsShareOneWindow(t *testing.T) {
	e := setup(t, "60s")
	a := e.getAsync(t, "sb://mihomo-api/password")
	e.waitShown(t, 1)
	b := e.getAsync(t, "sb://mihomo-api/password")
	// второй такой же запрос присоединился к первому
	for i := 0; ; i++ {
		e.srv.mu.Lock()
		n := 0
		for _, pr := range e.srv.pending {
			n = pr.waiters
		}
		e.srv.mu.Unlock()
		if n == 2 {
			break
		}
		if i > 300 {
			t.Fatal("duplicate did not join")
		}
		time.Sleep(10 * time.Millisecond)
	}
	id, token, _ := e.ui.last()
	resp := e.srv.approver(e.cfg, proto.Request{Op: proto.OpShow, ID: id})
	var sum Summary
	json.Unmarshal(resp.Summary, &sum)
	if sum.Coalesced != 2 || sum.Queue != 0 {
		t.Fatalf("summary: coalesced %d queue %d", sum.Coalesced, sum.Queue)
	}
	e.decide(proto.AllowOnce)(id, token)
	for _, ch := range []chan *proto.Response{a, b} {
		if r := <-ch; !r.OK || mac(r.Values["sb://mihomo-api/password"]) != mac("mihomo-NOT-REAL") {
			t.Fatalf("waiter: %+v", r)
		}
	}
	if n, _ := e.ui.count(); n != 1 {
		t.Fatalf("shown %d, want 1", n)
	}
	// другой запрос (другое поле) — своё окно
	e.ui.answer = e.decide(proto.Deny)
	if r := e.get(t, "env", "sb://keycloak-corp/password"); r.Error != "denied" {
		t.Fatalf("other: %+v", r)
	}
}

func TestLockedScreenWaitsForUnlock(t *testing.T) {
	e := setup(t, "300ms")
	e.locked.Store(true)
	res := e.getAsync(t, "sb://mihomo-api/password")
	// заблокировано дольше таймаута: окна нет, отказа тоже
	time.Sleep(700 * time.Millisecond)
	if n, _ := e.ui.count(); n != 0 {
		t.Fatal("shown while locked")
	}
	select {
	case r := <-res:
		t.Fatalf("finished while locked: %+v", r)
	default:
	}
	e.ui.answer = e.decide(proto.AllowOnce)
	e.locked.Store(false)
	if r := <-res; !r.OK {
		t.Fatalf("after unlock: %+v", r)
	}
}

func TestLockHidesWindowAndInvalidatesToken(t *testing.T) {
	e := setup(t, "60s")
	res := e.getAsync(t, "sb://mihomo-api/password")
	e.waitShown(t, 1)
	id, oldToken, _ := e.ui.last()
	e.locked.Store(true)
	for i := 0; ; i++ {
		if _, c := e.ui.count(); c >= 1 {
			break
		}
		if i > 300 {
			t.Fatal("window not hidden on lock")
		}
		time.Sleep(10 * time.Millisecond)
	}
	// панель, закрытая блокировкой, шлёт «Отклонить» со старым ключом — не считается
	if r := e.srv.approver(e.cfg, proto.Request{Op: proto.OpDecide, ID: id, Decision: proto.Deny, Token: oldToken}); r.OK {
		t.Fatal("stale window decided")
	}
	e.ui.answer = e.decide(proto.AllowOnce)
	e.locked.Store(false)
	e.waitShown(t, 2)
	if r := <-res; !r.OK {
		t.Fatalf("after unlock: %+v", r)
	}
	if _, tok, _ := e.ui.last(); tok == oldToken {
		t.Fatal("token not rotated")
	}
}

func TestLockedWaitIsCapped(t *testing.T) {
	e := setup(t, "60s", "200ms")
	e.locked.Store(true)
	if r := e.get(t, "env", "sb://mihomo-api/password"); r.OK || r.Error != "timeout" {
		t.Fatalf("locked forever: %+v", r)
	}
}

func TestQuietWindowWhenRequesterNotFocused(t *testing.T) {
	e := setup(t, "60s")
	e.focused.Store(false)
	got := make(chan Summary, 1)
	e.ui.answer = func(id, token string) {
		var s Summary
		json.Unmarshal(e.srv.approver(e.cfg, proto.Request{Op: proto.OpShow, ID: id}).Summary, &s)
		got <- s
		e.decide(proto.Deny)(id, token)
	}
	e.get(t, "env", "sb://mihomo-api/password")
	if _, _, quiet := e.ui.last(); !quiet {
		t.Fatal("window took the keyboard while the requester was not focused")
	}
	if s := <-got; !s.Quiet {
		t.Fatal("summary.quiet")
	}
}

// «Не спрашивать снова в этом терминале»: каждое использование продлевает разрешение (как сессия
// 1Password CLI), но не дальше grant_max.
func TestGrantSlidesAndIsCapped(t *testing.T) {
	e := setup(t, "60s")
	base := time.Now()
	at := func(d time.Duration) { e.srv.Now = func() time.Time { return base.Add(d) } }
	e.ui.answer = e.decide(proto.AllowTTL)
	if r := e.get(t, "env", "sb://mihomo-api/password"); !r.OK {
		t.Fatal(r.Error)
	}
	e.ui.answer = e.decide(proto.Deny)
	for _, d := range []time.Duration{10 * time.Minute, 24 * time.Minute, 38 * time.Minute} {
		at(d)
		if r := e.get(t, "env", "sb://mihomo-api/password"); !r.OK {
			t.Fatalf("+%v: grant should still be alive (used recently): %s", d, r.Error)
		}
	}
	// 15 минут без использования — спросит снова
	at(54 * time.Minute)
	if r := e.get(t, "env", "sb://mihomo-api/password"); r.OK {
		t.Fatal("idle grant used")
	}

	// потолок: grant_max = 20m — даже при частом использовании
	raw, _ := os.ReadFile(filepath.Join(e.dir, "policy.toml"))
	os.WriteFile(filepath.Join(e.dir, "policy.toml"), []byte(strings.Replace(string(raw), `grant_max = "12h"`, `grant_max = "20m"`, 1)), 0o600)
	at(0)
	e.ui.answer = e.decide(proto.AllowTTL)
	if r := e.get(t, "env", "sb://keycloak-corp/password"); !r.OK {
		t.Fatal(r.Error)
	}
	e.ui.answer = e.decide(proto.Deny)
	at(10 * time.Minute)
	if r := e.get(t, "env", "sb://keycloak-corp/password"); !r.OK {
		t.Fatal("+10m: grant should be alive")
	}
	at(21 * time.Minute)
	if r := e.get(t, "env", "sb://keycloak-corp/password"); r.OK {
		t.Fatal("grant outlived grant_max")
	}
}
