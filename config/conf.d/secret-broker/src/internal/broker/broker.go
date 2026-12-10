// Package broker — сам привратник: сокет, кто просит, правило, окно, грант, значение, журнал.
package broker

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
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
	Show(id string) error
	Close()
}

// CommandUI — окно через команды (по умолчанию `noctalia msg panel-open …`).
type CommandUI struct{ Open, CloseCmd []string }

func (u CommandUI) Show(id string) error {
	if len(u.Open) == 0 {
		return errors.New("approver.open_command не задан")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, u.Open[0], append(u.Open[1:], id)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (u CommandUI) Close() {
	if len(u.CloseCmd) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	exec.CommandContext(ctx, u.CloseCmd[0], u.CloseCmd[1:]...).Run()
}

type Server struct {
	Socket   string
	CfgDir   string
	Home     string
	ProcRoot string
	SelfExe  string // бинарник sb: клиент обязан быть им (сверяем exe пира)
	Audit    *audit.Log
	UI       ApproverUI // nil — окно из policy.toml [approver]
	// Backends по схеме; nil — по конфигу (bw → Bitwarden, selftest).
	Backends map[string]backend.Backend
	Now      func() time.Time
	// ShowDelay — пауза перед показом следующего запроса (окно успевает закрыться).
	ShowDelay time.Duration

	mu      sync.Mutex
	pending map[string]*pendingReq
	queue   []string
	shown   string
	grants  map[string]grant
	lastCfg *policy.Config
}

type pendingReq struct {
	sum      Summary
	decision chan string
	deadline time.Time
}

type grant struct {
	expires time.Time
	anchor  peer.Process
	item    string
	field   string
	who     string
}

// Summary — то, что видит окно. Без значений.
type Summary struct {
	ID        string        `json:"id"`
	Who       policy.Who    `json:"who"`
	Chain     []string      `json:"chain"`
	Cwd       string        `json:"cwd"`
	Items     []SummaryItem `json:"items"`
	Delivery  string        `json:"delivery"`
	Command   string        `json:"command"`
	Reason    string        `json:"reason,omitempty"`
	Rule      string        `json:"rule"`
	GrantTTL  int           `json:"grant_ttl_s"` // 0 — кнопки «на N минут» нет
	Timeout   int           `json:"timeout_s"`
	ExpiresIn int           `json:"expires_in_s"`
	Queue     int           `json:"queue"` // сколько ещё ждут после этого
}

type SummaryItem struct {
	Item    string   `json:"item"`
	Title   string   `json:"title"`
	Backend string   `json:"backend"`
	Fields  []string `json:"fields"`
	Labels  []string `json:"labels,omitempty"`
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
	if s.Backends != nil {
		return s.Backends
	}
	m := map[string]backend.Backend{"selftest": backend.Selftest{}}
	if bw, err := backend.NewBitwarden(cfg.Policy.Backends.Bitwarden.URL); err == nil {
		m["bw"] = bw
	} else {
		log.Printf("bitwarden: %v", err)
	}
	return m
}

func (s *Server) ui(cfg *policy.Config) ApproverUI {
	if s.UI != nil {
		return s.UI
	}
	return CommandUI{Open: cfg.Policy.Approver.OpenCommand, CloseCmd: cfg.Policy.Approver.CloseCommand}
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
		reply(c, s.approver(req))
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
			if st.State == "locked" || st.State == "unauthenticated" {
				return done("error", fail("vault_locked", be.Name()+": сейф закрыт ("+st.State+")"))
			}
			return done("error", fail("backend_unavailable", be.Name()+": "+st.Detail))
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
		g, ok := s.grants[grantKey(who, p.Anchor, w.r, req.Delivery)]
		if ok && now.Before(g.expires) && peer.Alive(s.ProcRoot, g.anchor) {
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
			for _, w := range ask {
				s.grants[grantKey(who, p.Anchor, w.r, req.Delivery)] = grant{
					expires: s.now().Add(ttl), anchor: p.Anchor, item: w.r.Item, field: w.r.Field, who: who.Name,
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
		v, err := bes[w.item.Backend()].Get(ctx, w.item.Target(), w.r.Field)
		if err != nil {
			code := "backend_error"
			for _, e := range []error{backend.ErrLocked, backend.ErrPremium, backend.ErrNotFound, backend.ErrAmbiguous, backend.ErrUnavailable} {
				if errors.Is(err, e) {
					code = e.Error()
				}
			}
			return done("error", fail(code, fmt.Sprintf("%s/%s: %v", w.r.Item, w.r.Field, err)))
		}
		vals[w.r.String()] = v
	}
	return done(decision, proto.Response{OK: true, Values: vals})
}

// askUser ставит запрос в очередь окна и ждёт решения, таймаута или ухода клиента.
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
		Command: strings.Join(req.Command, " "), Reason: req.Reason, GrantTTL: int(ttl.Seconds()),
		Timeout: int(timeout.Seconds()),
	}
	sum.Who.Process.Exe = s.shortHome(sum.Who.Process.ExePath())
	sum.Who.Process.Cwd = s.shortHome(sum.Who.Process.Cwd)
	for _, q := range p.Chain {
		sum.Chain = append(sum.Chain, q.Comm)
	}
	byItem := map[string]int{}
	rules := []string{}
	for _, w := range all {
		if !slices.Contains(rules, w.dec.Rule) {
			rules = append(rules, w.dec.Rule)
		}
		i, ok := byItem[w.r.Item]
		if !ok {
			title := w.item.Title
			if title == "" {
				title = w.item.Name
			}
			be := "Bitwarden"
			if w.item.Backend() == "selftest" {
				be = "selftest"
			}
			sum.Items = append(sum.Items, SummaryItem{Item: w.r.Item, Title: title, Backend: be, Labels: w.item.Labels})
			i = len(sum.Items) - 1
			byItem[w.r.Item] = i
		}
		sum.Items[i].Fields = append(sum.Items[i].Fields, w.r.Field)
	}
	sum.Rule = strings.Join(rules, "; ")

	pr := &pendingReq{sum: sum, decision: make(chan string, 1), deadline: s.now().Add(timeout)}
	s.mu.Lock()
	s.pending[id] = pr
	s.queue = append(s.queue, id)
	s.mu.Unlock()
	s.showNext(cfg, 0)

	var dec string
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case dec = <-pr.decision:
	case <-timer.C:
		dec = "timeout"
	case <-ctx.Done():
		dec = "cancelled"
	}
	s.mu.Lock()
	delete(s.pending, id)
	s.queue = slices.DeleteFunc(s.queue, func(x string) bool { return x == id })
	wasShown := s.shown == id
	if wasShown {
		s.shown = ""
	}
	s.mu.Unlock()
	if wasShown && (dec == "timeout" || dec == "cancelled") {
		s.ui(cfg).Close()
	}
	s.showNext(cfg, s.ShowDelay)
	return dec, ttl
}

// showNext открывает окно для первого в очереди, если сейчас ничего не показано.
func (s *Server) showNext(cfg *policy.Config, delay time.Duration) {
	go func() {
		if delay > 0 {
			time.Sleep(delay)
		}
		s.mu.Lock()
		if s.shown != "" || len(s.queue) == 0 {
			s.mu.Unlock()
			return
		}
		id := s.queue[0]
		s.shown = id
		pr := s.pending[id]
		s.mu.Unlock()
		if err := s.ui(cfg).Show(id); err != nil {
			log.Printf("%s: окно не открылось: %v", id, err)
			select {
			case pr.decision <- "no_approver":
			default:
			}
		}
	}()
}

func (s *Server) approver(req proto.Request) proto.Response {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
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
		b, _ := json.Marshal(list)
		return proto.Response{OK: true, Pending: b}
	case proto.OpShow:
		id := req.ID
		if id == "" && len(s.queue) > 0 {
			id = s.queue[0]
		}
		if s.pending[id] == nil {
			return fail("not_pending", "нет такого запроса (уже решён или истёк)")
		}
		b, _ := json.Marshal(sumOf(id))
		return proto.Response{OK: true, Summary: b}
	case proto.OpDecide:
		pr := s.pending[req.ID]
		if pr == nil {
			return fail("not_pending", "нет такого запроса (уже решён или истёк)")
		}
		switch req.Decision {
		case proto.AllowOnce, proto.Deny:
		case proto.AllowTTL:
			if pr.sum.GrantTTL <= 0 {
				return fail("bad_request", "для этого запроса нет варианта «на время»")
			}
		default:
			return fail("bad_request", "решение: allow_once, allow_ttl или deny")
		}
		select {
		case pr.decision <- req.Decision:
		default:
			return fail("not_pending", "решение уже принято")
		}
		return proto.Response{OK: true}
	}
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
	for _, name := range []string{"bw", "selftest"} {
		if be := s.backends(cfg)[name]; be != nil {
			st.Backends = append(st.Backends, be.Status(ctx))
		}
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
