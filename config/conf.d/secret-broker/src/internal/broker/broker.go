// Package broker — сам привратник: сокет, кто просит, правило, окно, грант, значение, журнал.
package broker

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"dotfox.dev/secret-broker/internal/audit"
	"dotfox.dev/secret-broker/internal/backend"
	"dotfox.dev/secret-broker/internal/peer"
	"dotfox.dev/secret-broker/internal/policy"
	"dotfox.dev/secret-broker/internal/proto"
	"dotfox.dev/secret-broker/internal/ref"
)

// ApproverUI показывает и прячет окно одобрения. Само решение приходит отдельным запросом
// OpDecide от процесса-ответчика (плагин Noctalia → `sb approver decide`).
type ApproverUI interface {
	// Show открывает окно запроса id. token — ключ именно этого экземпляра окна: решение без
	// него брокер не примет. quiet — окно без захвата клавиатуры (человек занят другим окном).
	Show(id, token string, quiet bool) error
	Close()
}

// CommandUI — окно через команды (по умолчанию `noctalia msg panel-open …`).
type CommandUI struct{ Open, OpenQuiet, CloseCmd, CloseQuiet []string }

func run(argv []string, extra ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, argv[0], append(slices.Clone(argv[1:]), extra...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (u CommandUI) Show(id, token string, quiet bool) error {
	open := u.Open
	if quiet && len(u.OpenQuiet) > 0 {
		open = u.OpenQuiet
	}
	if len(open) == 0 {
		return errors.New("approver.open_command не задан")
	}
	return run(open, id+":"+token)
}

// Close закрывает оба варианта окна: `panel-close <id панели>` трогает панель, только если она открыта.
func (u CommandUI) Close() {
	for _, c := range [][]string{u.CloseCmd, u.CloseQuiet} {
		if len(c) > 0 {
			run(c)
		}
	}
}

type Server struct {
	Socket   string
	CfgDir   string
	Home     string
	ProcRoot string
	SelfExe  string // бинарник sb: клиент обязан быть им (сверяем exe пира)
	Audit    *audit.Log
	UI       ApproverUI // nil — окно из policy.toml [approver]
	// Backends по схеме — заменяют поднятые из policy.toml [backends.*] (для тестов).
	Backends map[string]backend.Backend
	Now      func() time.Time
	// ShowDelay — пауза перед показом следующего запроса (окно успевает закрыться).
	ShowDelay time.Duration
	// Tick — как часто сторож запроса смотрит на таймер и блокировку экрана (0 — 250 мс).
	Tick time.Duration
	// Locked — экран заблокирован (nil — LockedHint графической сессии в logind; его ставит
	// экран блокировки Noctalia).
	Locked func() bool
	// Focused — окно запросчика в фокусе (nil — approver.focus_command).
	Focused func(cfg *policy.Config, chain []peer.Process) bool
	// LookupHost — короткое имя машины по IP для «по SSH с …» (nil — обратный DNS, 300 мс).
	LookupHost func(ip string) string
	// Expired — запрос отклонён по таймауту, никто не ответил (nil — approver.expired_command).
	Expired func(cfg *policy.Config, sum Summary)

	mu      sync.Mutex
	pending map[string]*pendingReq
	byKey   map[string]*pendingReq // одинаковые запросы ждут одно окно
	queue   []string
	shown   string
	grants  map[string]grant
	lastCfg *policy.Config

	lockMu  sync.Mutex
	lockAt  time.Time
	lockVal bool
}

type pendingReq struct {
	id    string
	key   string
	sum   Summary
	chain []peer.Process // для проверки фокуса при показе
	// token — ключ показанного сейчас окна; "" — окно не показано (или спрятано блокировкой)
	token string
	// deadline — по монотонным часам; пока экран заблокирован, сдвигается вперёд
	deadline  time.Time
	lockedFor time.Duration
	waiters   int // сколько клиентов ждут этого решения
	done      chan struct{}
	result    string // решение; пишется один раз до close(done)
}

type grant struct {
	expires time.Time // продлевается при каждом использовании
	hardEnd time.Time // дальше не продлевается
	anchor  peer.Process
	item    string
	field   string
	who     string
}

// Summary — то, что видит окно. Без значений.
type Summary struct {
	ID          string        `json:"id"`
	Who         policy.Who    `json:"who"`
	App         string        `json:"app"`                // имя бинарника запросчика ("" — процесс уже завершился)
	SSHFrom     string        `json:"ssh_from,omitempty"` // откуда SSH-сессия: имя машины или IP
	Chain       []string      `json:"chain"`
	Cwd         string        `json:"cwd"`
	Items       []SummaryItem `json:"items"`
	Delivery    string        `json:"delivery"`
	Command     string        `json:"command"`
	CommandName string        `json:"command_name"` // в какую команду уйдут значения (имя бинарника)
	Reason      string        `json:"reason,omitempty"`
	Rule        string        `json:"rule"`
	GrantTTL    int           `json:"grant_ttl_s"` // 0 — переключателя «не спрашивать в этом терминале» нет
	Timeout     int           `json:"timeout_s"`
	ExpiresIn   int           `json:"expires_in_s"`
	Queue       int           `json:"queue"`     // сколько ещё ждут после этого
	Coalesced   int           `json:"coalesced"` // сколько одинаковых запросов ждут этого окна
	Quiet       bool          `json:"quiet"`     // окно открыто без клавиатуры
}

type SummaryItem struct {
	Item        string   `json:"item"`
	Title       string   `json:"title"`
	Backend     string   `json:"backend"`                // имя менеджера паролей записи
	BackendIcon string   `json:"backend_icon,omitempty"` // его значок; пусто — окно рисует замок
	Fields      []string `json:"fields"`
	Labels      []string `json:"labels,omitempty"`
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) init() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		s.pending = map[string]*pendingReq{}
		s.byKey = map[string]*pendingReq{}
		s.grants = map[string]grant{}
	}
}

// Listen создаёт каталог сокета 0700 и сокет 0600; старый сокет удаляет, если никто не слушает.
func Listen(sock string) (*net.UnixListener, error) {
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		return nil, err
	}
	if err := os.Chmod(filepath.Dir(sock), 0o700); err != nil {
		return nil, err
	}
	if c, err := net.Dial("unix", sock); err == nil {
		c.Close()
		return nil, fmt.Errorf("%s: брокер уже запущен", sock)
	}
	os.Remove(sock)
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(sock, 0o600); err != nil {
		l.Close()
		return nil, err
	}
	return l, nil
}

func (s *Server) Serve(l *net.UnixListener) error {
	s.init()
	for {
		c, err := l.AcceptUnix()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go s.handle(c)
	}
}

func (s *Server) config() (*policy.Config, error) {
	cfg, err := policy.Load(s.CfgDir, s.Home)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.lastCfg = cfg
	s.mu.Unlock()
	return cfg, nil
}

func (s *Server) backends(cfg *policy.Config) map[string]backend.Backend {
	m := map[string]backend.Backend{}
	for k, v := range cfg.Backends {
		m[k] = v
	}
	for k, v := range s.Backends {
		m[k] = v
	}
	return m
}

// beInfo — описание бэкенда для ответа клиенту.
func beInfo(be backend.Backend) *proto.BackendInfo {
	i := be.Info()
	return &proto.BackendInfo{Name: i.Name, Icon: i.Icon, Unlock: i.Unlock}
}

func (s *Server) ui(cfg *policy.Config) ApproverUI {
	if s.UI != nil {
		return s.UI
	}
	a := cfg.Policy.Approver
	return CommandUI{Open: a.OpenCommand, OpenQuiet: a.OpenQuietCommand, CloseCmd: a.CloseCommand, CloseQuiet: a.CloseQuietCommand}
}

func reply(c net.Conn, r proto.Response) {
	c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	json.NewEncoder(c).Encode(r)
}

func fail(code, msg string) proto.Response { return proto.Response{Error: code, Message: msg} }

func (s *Server) handle(c *net.UnixConn) {
	defer c.Close()
	p, err := peer.FromConn(c, s.ProcRoot)
	if err != nil {
		reply(c, fail("peer", err.Error()))
		return
	}
	if p.UID != os.Getuid() {
		reply(c, fail("peer", "чужой пользователь"))
		return
	}
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	br := bufio.NewReaderSize(c, 64<<10)
	line, err := br.ReadSlice('\n')
	if err != nil {
		reply(c, fail("bad_request", "нет запроса"))
		return
	}
	var req proto.Request
	if err := json.Unmarshal(line, &req); err != nil {
		reply(c, fail("bad_request", err.Error()))
		return
	}
	c.SetReadDeadline(time.Time{})
	// клиент — только настоящий sb: другой бинарник мог бы попросить значение «в env»
	// и напечатать его (это не защита от кода под тем же UID, а от путаницы и самодельных клиентов)
	if p.Chain[0].ExePath() != s.SelfExe {
		reply(c, fail("unverified_client", fmt.Sprintf("клиент %s — не %s", p.Chain[0].ExePath(), s.SelfExe)))
		return
	}
	cfg, err := s.config()
	if err != nil {
		reply(c, fail("config_invalid", err.Error()))
		return
	}
	switch req.Op {
	case proto.OpGet:
		// клиент закрыл соединение (Ctrl+C) — запрос снимаем
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			buf := make([]byte, 1)
			br.Read(buf)
			cancel()
		}()
		reply(c, s.get(ctx, cfg, p, req))
	case proto.OpStatus:
		reply(c, s.status(cfg))
	case proto.OpPending, proto.OpShow, proto.OpDecide:
		if !isApprover(cfg, p) {
			reply(c, fail("not_approver", "отвечать на запросы может только окно Noctalia"))
			return
		}
		reply(c, s.approver(cfg, req))
	default:
		reply(c, fail("bad_request", "неизвестная операция "+req.Op))
	}
}

func isApprover(cfg *policy.Config, p *peer.Peer) bool {
	exes := cfg.Policy.Approver.Exe
	if len(exes) == 0 {
		exes = []string{"/usr/bin/noctalia"}
	}
	for _, q := range p.Chain[1:] {
		if slices.Contains(exes, q.ExePath()) {
			return true
		}
	}
	return false
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) shortHome(p string) string {
	if s.Home != "" && (p == s.Home || strings.HasPrefix(p, s.Home+"/")) {
		return "~" + strings.TrimPrefix(p, s.Home)
	}
	return p
}

type wanted struct {
	r    ref.Ref
	item *policy.Item
	dec  policy.Decision
}

func grantKey(who policy.Who, anchor peer.Process, r ref.Ref, delivery string) string {
	h := sha256.Sum256([]byte(strings.Join([]string{who.Name, who.Process.ExePath(), anchor.Key(), r.Item, r.Field, delivery}, "\x00")))
	return hex.EncodeToString(h[:])
}

func (s *Server) get(ctx context.Context, cfg *policy.Config, p *peer.Peer, req proto.Request) proto.Response {
	who := cfg.Identify(p.Chain)
	id := newID()
	entry := audit.Entry{
		ID: id, Requester: who.Name, Kind: who.Kind, Exe: who.Process.ExePath(), PID: who.Process.PID,
		Cwd: p.Chain[0].Cwd, ViaSSH: who.ViaSSH, Command: req.Command, Reason: req.Reason, Delivery: req.Delivery,
	}
	done := func(decision string, r proto.Response) proto.Response {
		entry.Decision = decision
		if r.Error != "" {
			entry.Error = r.Error
		}
		if err := s.Audit.Write(entry); err != nil {
			log.Printf("журнал: %v", err)
		}
		log.Printf("%s %s(%s pid %d) %v → %s %s", id, who.Name, who.Kind, who.Process.PID, entry.Refs, decision, r.Error)
		return r
	}

	if req.Delivery != "env" && req.Delivery != "stdout" {
		return done("deny_bad_request", fail("bad_request", "delivery: env или stdout"))
	}
	if len(req.Refs) == 0 || len(req.Refs) > 32 {
		return done("deny_bad_request", fail("bad_request", "нужно от 1 до 32 ссылок"))
	}
	var ws []wanted
	seen := map[ref.Ref]bool{}
	for _, raw := range req.Refs {
		r, err := ref.Parse(raw)
		if err != nil {
			return done("deny_bad_request", fail("bad_request", err.Error()))
		}
		entry.Refs = append(entry.Refs, audit.Ref{Item: r.Item, Field: r.Field})
		if seen[r] {
			continue
		}
		seen[r] = true
		it := cfg.Items[r.Item]
		if it == nil {
			return done("deny_unknown_item", fail("unknown_item", fmt.Sprintf("записи %q нет в items.toml", r.Item)))
		}
		if !it.AllowsField(r.Field) {
			return done("deny_field", fail("field_not_allowed", fmt.Sprintf("у %s можно просить только %v", r.Item, it.Fields)))
		}
		d := cfg.Evaluate(who, it)
		if d.Action == policy.Deny {
			entry.Rule = d.Rule
			return done("deny_policy", fail("denied", fmt.Sprintf("%s: запрещено правилом (%s)", r.Item, d.Rule)))
		}
		if req.Delivery == "stdout" && !d.AllowStdout {
			entry.Rule = d.Rule
			return done("deny_stdout", fail("stdout_not_allowed",
				fmt.Sprintf("%s: вывод значения в stdout запрещён (allow_stdout в policy.toml); используй sb run --env", r.Item)))
		}
		ws = append(ws, wanted{r, it, d})
	}

	// сейф закрыт — окно не показываем: «да» всё равно не дало бы значения
	bes := s.backends(cfg)
	checked := map[string]bool{}
	for _, w := range ws {
		name := w.item.Backend()
		if checked[name] {
			continue
		}
		checked[name] = true
		be := bes[name]
		if be == nil {
			return done("error", fail("backend_unavailable", "нет бэкенда "+name))
		}
		if st := be.Status(ctx); !st.Ready() {
			code, msg := "backend_unavailable", be.Info().Name+": "+st.Detail
			if st.State == "locked" || st.State == "unauthenticated" {
				code, msg = "vault_locked", be.Info().Name+": сейф закрыт ("+st.State+")"
			}
			r := fail(code, msg)
			r.Backend = beInfo(be)
			return done("error", r)
		}
	}

	// что спрашивать: правило ask и нет живого гранта
	now := s.now()
	var ask []wanted
	usedGrant := false
	s.mu.Lock()
	for _, w := range ws {
		if w.dec.Action == policy.Allow {
			continue
		}
		k := grantKey(who, p.Anchor, w.r, req.Delivery)
		g, ok := s.grants[k]
		if ok && now.Before(g.expires) && peer.Alive(s.ProcRoot, g.anchor) {
			// пользуются — продлеваем, но не дальше потолка
			g.expires = now.Add(w.dec.GrantTTL)
			if g.expires.After(g.hardEnd) {
				g.expires = g.hardEnd
			}
			s.grants[k] = g
			usedGrant = true
			continue
		}
		ask = append(ask, w)
	}
	s.mu.Unlock()
	rules := []string{}
	for _, w := range ws {
		if !slices.Contains(rules, w.dec.Rule) {
			rules = append(rules, w.dec.Rule)
		}
	}
	entry.Rule = strings.Join(rules, "; ")

	decision := "allow_policy"
	if usedGrant {
		decision = "allow_grant"
	}
	if len(ask) > 0 {
		dec, ttl := s.askUser(ctx, cfg, id, who, p, req, ws, ask)
		switch dec {
		case proto.AllowOnce:
			decision = "allow_once"
		case proto.AllowTTL:
			decision = "allow_ttl"
			entry.TTL = int(ttl.Seconds())
			s.mu.Lock()
			now := s.now()
			for _, w := range ask {
				s.grants[grantKey(who, p.Anchor, w.r, req.Delivery)] = grant{
					expires: now.Add(ttl), hardEnd: now.Add(cfg.Policy.Defaults.GrantMax.Duration),
					anchor: p.Anchor, item: w.r.Item, field: w.r.Field, who: who.Name,
				}
			}
			s.mu.Unlock()
		case "timeout":
			return done("deny_timeout", fail("timeout", "никто не ответил — отказ"))
		case "cancelled":
			return done("deny_cancelled", fail("cancelled", "клиент ушёл"))
		case "no_approver":
			return done("deny_no_approver", fail("no_approver", "окно одобрения не открылось (Noctalia запущена?)"))
		default:
			return done("deny_user", fail("denied", "отклонено"))
		}
	}

	vals := map[string]string{}
	for _, w := range ws {
		be := bes[w.item.Backend()]
		v, err := be.Get(ctx, w.item.Target(), w.r.Field)
		if err != nil {
			code := "backend_error"
			for _, e := range backend.Codes {
				if errors.Is(err, e) {
					code = e.Error()
				}
			}
			r := fail(code, fmt.Sprintf("%s/%s: %v", w.r.Item, w.r.Field, err))
			r.Backend = beInfo(be)
			return done("error", r)
		}
		vals[w.r.String()] = v
	}
	return done(decision, proto.Response{OK: true, Values: vals})
}

// askUser ставит запрос в очередь окна и ждёт решения, таймаута или ухода клиента.
// Такой же запрос (тот же запросчик, вкладка, записи, способ и команда), который уже ждёт окна,
// не открывает второе окно: клиент ждёт то же решение.
func (s *Server) askUser(ctx context.Context, cfg *policy.Config, id string, who policy.Who, p *peer.Peer,
	req proto.Request, all, ask []wanted) (string, time.Duration) {
	timeout := cfg.Policy.Defaults.Timeout.Duration
	ttl := time.Duration(-1)
	for _, w := range ask {
		if ttl < 0 || w.dec.GrantTTL < ttl {
			ttl = w.dec.GrantTTL
		}
	}
	sum := Summary{
		ID: id, Who: who, Cwd: s.shortHome(p.Chain[0].Cwd), Delivery: req.Delivery,
		Command: shellJoin(req.Command), Reason: req.Reason, GrantTTL: int(ttl.Seconds()),
		Timeout: int(timeout.Seconds()), Coalesced: 1,
	}
	if len(req.Command) > 0 {
		sum.CommandName = filepath.Base(req.Command[0])
	}
	if !who.Known && who.Process.PID > 0 {
		sum.App = filepath.Base(who.Process.ExePath())
		if who.Process.Exe == "" {
			sum.App = who.Process.Comm
		}
	}
	if who.ViaSSH {
		sum.SSHFrom = s.sshFrom(p.Chain)
	}
	sum.Who.Process.Exe = s.shortHome(sum.Who.Process.ExePath())
	sum.Who.Process.Cwd = s.shortHome(sum.Who.Process.Cwd)
	for _, q := range p.Chain {
		sum.Chain = append(sum.Chain, q.Comm)
	}
	byItem := map[string]int{}
	rules := []string{}
	refs := []string{}
	for _, w := range all {
		refs = append(refs, w.r.String())
		if !slices.Contains(rules, w.dec.Rule) {
			rules = append(rules, w.dec.Rule)
		}
		i, ok := byItem[w.r.Item]
		if !ok {
			title := w.item.Title
			if title == "" {
				title = w.item.Name
			}
			var bi backend.Info
			if be := s.backends(cfg)[w.item.Backend()]; be != nil {
				bi = be.Info()
			}
			sum.Items = append(sum.Items, SummaryItem{Item: w.r.Item, Title: title, Backend: bi.Name, BackendIcon: bi.Icon, Labels: w.item.Labels})
			i = len(sum.Items) - 1
			byItem[w.r.Item] = i
		}
		sum.Items[i].Fields = append(sum.Items[i].Fields, w.r.Field)
	}
	sum.Rule = strings.Join(rules, "; ")
	slices.Sort(refs)
	h := sha256.Sum256([]byte(strings.Join([]string{who.Name, who.Process.ExePath(), p.Anchor.Key(), req.Delivery,
		strings.Join(req.Command, "\x01"), strings.Join(refs, "\x01")}, "\x00")))
	key := hex.EncodeToString(h[:])

	s.mu.Lock()
	if pr := s.byKey[key]; pr != nil && pr.result == "" {
		pr.waiters++
		pr.sum.Coalesced = pr.waiters
		s.mu.Unlock()
		log.Printf("%s: такой же запрос уже ждёт окна (%s) — ждём то же решение", id, pr.id)
		return s.wait(ctx, cfg, pr), ttl
	}
	pr := &pendingReq{id: id, key: key, sum: sum, chain: p.Chain, deadline: time.Now().Add(timeout),
		waiters: 1, done: make(chan struct{})}
	s.pending[id] = pr
	s.byKey[key] = pr
	s.queue = append(s.queue, id)
	s.mu.Unlock()
	go s.watch(cfg, pr)
	s.showNext(cfg, 0)
	return s.wait(ctx, cfg, pr), ttl
}

// wait — решение по запросу; клиент ушёл — снимаем его, последний ушедший снимает запрос.
func (s *Server) wait(ctx context.Context, cfg *policy.Config, pr *pendingReq) string {
	select {
	case <-pr.done:
		return pr.result
	case <-ctx.Done():
	}
	s.mu.Lock()
	pr.waiters--
	last := pr.waiters == 0
	if !last {
		pr.sum.Coalesced = pr.waiters
	}
	s.mu.Unlock()
	if last {
		s.resolve(cfg, pr, "cancelled")
	}
	return "cancelled"
}

// watch — сторож запроса: таймаут и блокировка экрана. Пока экран заблокирован, окна не видно —
// таймер стоит, окно прячем (старый ключ окна больше не действует), после разблокировки
// показываем заново. Ждём разблокировки не дольше defaults.locked_wait.
func (s *Server) watch(cfg *policy.Config, pr *pendingReq) {
	tick := s.Tick
	if tick <= 0 {
		tick = 250 * time.Millisecond
	}
	t := time.NewTicker(tick)
	defer t.Stop()
	last := time.Now()
	wasLocked := false
	for {
		select {
		case <-pr.done:
			return
		case <-t.C:
		}
		now := time.Now()
		dt := now.Sub(last)
		last = now
		locked := s.locked()
		hide, expired := false, false
		s.mu.Lock()
		if locked {
			pr.deadline = pr.deadline.Add(dt)
			pr.lockedFor += dt
			expired = pr.lockedFor > cfg.Policy.Defaults.LockedWait.Duration
			if s.shown == pr.id {
				s.shown, pr.token, hide = "", "", true
			}
		} else {
			expired = !now.Before(pr.deadline)
		}
		s.mu.Unlock()
		if hide {
			log.Printf("%s: экран заблокирован — окно спрятано, ждём разблокировки", pr.id)
			s.ui(cfg).Close()
		}
		if expired {
			s.resolve(cfg, pr, "timeout")
			return
		}
		if wasLocked && !locked {
			s.showNext(cfg, 0)
		}
		wasLocked = locked
	}
}

// resolve записывает решение (один раз), убирает запрос из очереди и будит всех, кто ждёт.
func (s *Server) resolve(cfg *policy.Config, pr *pendingReq, result string) bool {
	s.mu.Lock()
	if pr.result != "" {
		s.mu.Unlock()
		return false
	}
	pr.result = result
	delete(s.pending, pr.id)
	if s.byKey[pr.key] == pr {
		delete(s.byKey, pr.key)
	}
	s.queue = slices.DeleteFunc(s.queue, func(x string) bool { return x == pr.id })
	wasShown := s.shown == pr.id
	if wasShown {
		s.shown = ""
	}
	pr.token = ""
	sum := pr.sum
	s.mu.Unlock()
	if result == "timeout" {
		go s.expired(cfg, sum)
	}
	// окно закрывается само, когда решение из него; иначе (таймаут, клиент ушёл) — закрываем мы
	if wasShown && (result == "timeout" || result == "cancelled") {
		s.ui(cfg).Close()
	}
	close(pr.done)
	s.showNext(cfg, s.ShowDelay)
	return true
}

// shellJoin — команда для окна так, как её набрали бы в шелле (кавычки там, где они нужны).
func shellJoin(argv []string) string {
	out := make([]string, len(argv))
	for i, a := range argv {
		safe := a != ""
		for _, c := range a {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-_./=:@,+%", c)) {
				safe = false
				break
			}
		}
		if safe {
			out[i] = a
		} else {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(out, " ")
}

// expired сообщает, что запрос отклонён без ответа (уведомление: approver.expired_command).
func (s *Server) expired(cfg *policy.Config, sum Summary) {
	if s.Expired != nil {
		s.Expired(cfg, sum)
		return
	}
	argv := slices.Clone(cfg.Policy.Approver.ExpiredCommand)
	if len(argv) == 0 {
		return
	}
	if strings.HasPrefix(argv[0], "~/") {
		argv[0] = filepath.Join(s.Home, argv[0][2:])
	}
	b, err := json.Marshal(sum)
	if err != nil {
		return
	}
	if err := run(argv, string(b)); err != nil {
		log.Printf("%s: уведомление об отказе без ответа: %v", sum.ID, err)
	}
}

// showNext открывает окно для первого в очереди, если сейчас ничего не показано и экран не заблокирован.
func (s *Server) showNext(cfg *policy.Config, delay time.Duration) {
	go func() {
		if delay > 0 {
			time.Sleep(delay)
		}
		if s.locked() {
			return // покажет сторож запроса после разблокировки
		}
		s.mu.Lock()
		if s.shown != "" || len(s.queue) == 0 {
			s.mu.Unlock()
			return
		}
		id := s.queue[0]
		pr := s.pending[id]
		s.shown = id
		pr.token = newToken()
		token := pr.token
		s.mu.Unlock()
		quiet := !s.focused(cfg, pr.chain)
		s.mu.Lock()
		pr.sum.Quiet = quiet
		s.mu.Unlock()
		if err := s.ui(cfg).Show(id, token, quiet); err != nil {
			log.Printf("%s: окно не открылось: %v", id, err)
			s.resolve(cfg, pr, "no_approver")
		}
	}()
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// locked — экран заблокирован. Ответ logind кэшируем на секунду: сторожей может быть несколько.
func (s *Server) locked() bool {
	if s.Locked != nil {
		return s.Locked()
	}
	s.lockMu.Lock()
	defer s.lockMu.Unlock()
	if time.Since(s.lockAt) < time.Second {
		return s.lockVal
	}
	s.lockVal, s.lockAt = sessionLocked(), time.Now()
	return s.lockVal
}

// sessionLocked — LockedHint графической сессии пользователя (служба сессии сама в ней не состоит,
// поэтому берём Display пользователя). Нет logind или сессии — «не заблокирован».
func sessionLocked() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "loginctl", "show-user", strconv.Itoa(os.Getuid()), "-p", "Display", "--value").Output()
	sid := strings.TrimSpace(string(out))
	if err != nil || sid == "" {
		return false
	}
	out, err = exec.CommandContext(ctx, "loginctl", "show-session", sid, "-p", "LockedHint", "--value").Output()
	return err == nil && strings.TrimSpace(string(out)) == "yes"
}

// focused — окно запросчика (процесс из его цепочки, обычно терминал) сейчас в фокусе.
// Не в фокусе — окно одобрения открывается без захвата клавиатуры: человек печатает в другом
// окне, и его Enter не должен ни уйти в наше окно, ни потеряться (HIG: не менять фокус без
// действия человека). Фокус не узнать — считаем, что не в фокусе.
func (s *Server) focused(cfg *policy.Config, chain []peer.Process) bool {
	if s.Focused != nil {
		return s.Focused(cfg, chain)
	}
	a := cfg.Policy.Approver
	if len(a.FocusCommand) == 0 || len(a.OpenQuietCommand) == 0 {
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, a.FocusCommand[0], a.FocusCommand[1:]...).Output()
	if err != nil {
		log.Printf("focus_command: %v", err)
		return false
	}
	var w struct {
		PID int `json:"pid"`
	}
	if json.Unmarshal(out, &w) != nil || w.PID <= 0 {
		return false
	}
	for _, q := range chain[min(1, len(chain)):] {
		if q.PID == w.PID {
			return true
		}
	}
	return false
}

// sshFrom — откуда SSH-сессия: SSH_CONNECTION у процесса сразу под sshd (его ставит сам sshd),
// IP → короткое имя машины, если есть обратная запись.
func (s *Server) sshFrom(chain []peer.Process) string {
	for i := 1; i < len(chain); i++ {
		if !policy.IsSSHD(chain[i]) {
			continue
		}
		f := strings.Fields(peer.Getenv(s.ProcRoot, chain[i-1].PID, "SSH_CONNECTION"))
		if len(f) == 0 {
			return ""
		}
		if s.LookupHost != nil {
			if n := s.LookupHost(f[0]); n != "" {
				return n
			}
			return f[0]
		}
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		if names, err := net.DefaultResolver.LookupAddr(ctx, f[0]); err == nil && len(names) > 0 {
			if n, _, _ := strings.Cut(strings.TrimSuffix(names[0], "."), "."); n != "" {
				return n
			}
		}
		return f[0]
	}
	return ""
}

func (s *Server) approver(cfg *policy.Config, req proto.Request) proto.Response {
	s.mu.Lock()
	now := time.Now()
	sumOf := func(id string) Summary {
		pr := s.pending[id]
		sum := pr.sum
		sum.ExpiresIn = max(0, int(pr.deadline.Sub(now).Seconds()))
		sum.Queue = len(s.queue) - 1
		return sum
	}
	switch req.Op {
	case proto.OpPending:
		list := []Summary{}
		for _, id := range s.queue {
			list = append(list, sumOf(id))
		}
		s.mu.Unlock()
		b, _ := json.Marshal(list)
		return proto.Response{OK: true, Pending: b}
	case proto.OpShow:
		id := req.ID
		if id == "" && len(s.queue) > 0 {
			id = s.queue[0]
		}
		if s.pending[id] == nil {
			s.mu.Unlock()
			return fail("not_pending", "нет такого запроса (уже решён или истёк)")
		}
		sum := sumOf(id)
		s.mu.Unlock()
		b, _ := json.Marshal(sum)
		return proto.Response{OK: true, Summary: b}
	case proto.OpDecide:
		pr := s.pending[req.ID]
		if pr == nil {
			s.mu.Unlock()
			return fail("not_pending", "нет такого запроса (уже решён или истёк)")
		}
		// решение принимаем только от окна, которое брокер открыл для этого запроса
		if pr.token == "" || subtle.ConstantTimeCompare([]byte(req.Token), []byte(pr.token)) != 1 {
			s.mu.Unlock()
			log.Printf("%s: решение %q не от окна этого запроса — не принято", req.ID, req.Decision)
			return fail("bad_token", "решение не от окна этого запроса")
		}
		ttl := pr.sum.GrantTTL
		s.mu.Unlock()
		switch req.Decision {
		case proto.AllowOnce, proto.Deny:
		case proto.AllowTTL:
			if ttl <= 0 {
				return fail("bad_request", "для этого запроса нельзя «не спрашивать снова»")
			}
		default:
			return fail("bad_request", "решение: allow_once, allow_ttl или deny")
		}
		if !s.resolve(cfg, pr, req.Decision) {
			return fail("not_pending", "решение уже принято")
		}
		return proto.Response{OK: true}
	}
	s.mu.Unlock()
	return fail("bad_request", "?")
}

type grantInfo struct {
	Who       string `json:"who"`
	Item      string `json:"item"`
	Field     string `json:"field"`
	ExpiresIn int    `json:"expires_in_s"`
}

type statusInfo struct {
	Socket   string           `json:"socket"`
	Config   string           `json:"config"`
	Audit    string           `json:"audit"`
	Backends []backend.Status `json:"backends"`
	Pending  int              `json:"pending"`
	Grants   []grantInfo      `json:"grants"`
	Items    []string         `json:"items"`
}

func (s *Server) status(cfg *policy.Config) proto.Response {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	st := statusInfo{Socket: s.Socket, Config: s.CfgDir, Audit: s.Audit.Path(), Grants: []grantInfo{}}
	bes := s.backends(cfg)
	schemes := make([]string, 0, len(bes))
	for k := range bes {
		schemes = append(schemes, k)
	}
	slices.Sort(schemes)
	for _, k := range schemes {
		be := bes[k]
		bst := be.Status(ctx)
		bst.Name, bst.Icon = be.Info().Name, be.Info().Icon
		st.Backends = append(st.Backends, bst)
	}
	for name := range cfg.Items {
		st.Items = append(st.Items, name)
	}
	slices.Sort(st.Items)
	s.mu.Lock()
	st.Pending = len(s.queue)
	now := s.now()
	for k, g := range s.grants {
		if now.After(g.expires) || !peer.Alive(s.ProcRoot, g.anchor) {
			delete(s.grants, k)
			continue
		}
		st.Grants = append(st.Grants, grantInfo{Who: g.who, Item: g.item, Field: g.field, ExpiresIn: int(g.expires.Sub(now).Seconds())})
	}
	s.mu.Unlock()
	b, _ := json.Marshal(st)
	return proto.Response{OK: true, Status: b}
}
