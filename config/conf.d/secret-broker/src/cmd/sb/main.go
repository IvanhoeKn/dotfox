// sb — клиент посредника секретов и сам посредник (secret-brokerd — тот же бинарник).
//
//	sb run --env ИМЯ=sb://запись/поле … [--env-file файл] [--reason текст] -- команда …
//	sb get sb://запись/поле        значение в stdout (только если в policy.toml allow_stdout)
//	sb status | sb log [-n N] | sb check | sb version
//	sb daemon                      (= secret-brokerd)
//	sb approver pending|show [id]|decide <id> allow_once|allow_ttl|deny <ключ окна>   (для окна Noctalia)
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"dotfox.dev/secret-broker/internal/audit"
	"dotfox.dev/secret-broker/internal/broker"
	"dotfox.dev/secret-broker/internal/policy"
	"dotfox.dev/secret-broker/internal/proto"
	"dotfox.dev/secret-broker/internal/ref"
)

// BuildID ставит setup.sh (-ldflags -X): хеш исходников, по нему он понимает, что пересобирать не надо.
var BuildID = "dev"

func main() {
	args := os.Args[1:]
	if filepath.Base(os.Args[0]) == "secret-brokerd" {
		args = append([]string{"daemon"}, args...)
	}
	if len(args) == 0 {
		usage()
	}
	var err error
	switch args[0] {
	case "run":
		err = cmdRun(args[1:])
	case "get":
		err = cmdGet(args[1:])
	case "status":
		err = cmdStatus()
	case "log":
		err = cmdLog(args[1:])
	case "check":
		err = cmdCheck()
	case "daemon":
		err = cmdDaemon()
	case "approver":
		err = cmdApprover(args[1:])
	case "version", "--version":
		fmt.Println("sb", BuildID)
	case "-h", "--help", "help":
		usage()
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "sb:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, tr(`usage:
  sb run --env NAME=sb://item/field ... [--env-file FILE] [--reason TEXT] -- command [args...]
  sb get sb://item/field     print the value (only where policy.toml sets allow_stdout)
  sb status                  broker, password managers and active grants
  sb log [-n N]              recent requests (no values)
  sb check                   validate policy.toml and items.toml
`, `использование:
  sb run --env ИМЯ=sb://запись/поле ... [--env-file ФАЙЛ] [--reason ТЕКСТ] -- команда [аргументы...]
  sb get sb://запись/поле    вывести значение (только где в policy.toml есть allow_stdout)
  sb status                  брокер, менеджеры паролей и действующие разрешения
  sb log [-n N]              последние запросы (без значений)
  sb check                   проверить policy.toml и items.toml
`))
	os.Exit(2)
}

func ru() bool {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return strings.HasPrefix(v, "ru")
		}
	}
	return false
}

func tr(en, ruText string) string {
	if ru() {
		return ruText
	}
	return en
}

func home() string { h, _ := os.UserHomeDir(); return h }

func cfgDir() string {
	if d := os.Getenv("SB_CONFIG_DIR"); d != "" {
		return d
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home(), ".config")
	}
	return filepath.Join(base, "secret-broker")
}

func auditPath() string {
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		base = filepath.Join(home(), ".local", "state")
	}
	return filepath.Join(base, "secret-broker", "audit.jsonl")
}

// понятные сообщения по кодам ошибок брокера
func explain(r *proto.Response) error {
	msgs := map[string][2]string{
		"denied":             {"denied", "отказано"},
		"timeout":            {"no answer in time, denied (ask again when Сёма is at the laptop)", "никто не ответил вовремя — отказ"},
		"stdout_not_allowed": {"printing this value is not allowed; use sb run --env", "выводить это значение нельзя; используй sb run --env"},
		"no_approver":        {"the approval window did not open (is Noctalia running?)", "окно одобрения не открылось (Noctalia запущена?)"},
		"unknown_item":       {"no such item in items.toml", "такой записи нет в items.toml"},
	}
	text := r.Error
	if m, ok := msgs[r.Error]; ok {
		text = tr(m[0], m[1])
	}
	if t := backendText(r); t != "" {
		text = t
		if r.Error == "vault_locked" {
			return errors.New(text) // подробность «сейф закрыт (locked)» повторяла бы то же самое
		}
	}
	if r.Message != "" {
		text += " (" + r.Message + ")"
	}
	return errors.New(text)
}

// backendText — ошибка менеджера паролей общими словами: имя и «как открыть» приходят от бэкенда
// (policy.toml [backends.*]), sb не знает, какой это менеджер.
func backendText(r *proto.Response) string {
	b := r.Backend
	if b == nil {
		return ""
	}
	name := b.Name
	if name == "" {
		name = tr("the password manager", "менеджер паролей")
	}
	switch r.Error {
	case "vault_locked":
		lang := "en"
		if ru() {
			lang = "ru"
		}
		if how := b.Unlock[lang]; how != "" {
			return fmt.Sprintf(tr("%s is locked: unlock it (%s) and retry", "%s закрыт: открой его (%s) и повтори"), name, how)
		}
		return fmt.Sprintf(tr("%s is locked: unlock it and retry", "%s закрыт: открой его и повтори"), name)
	case "field_unavailable":
		return fmt.Sprintf(tr("%s does not give out this field", "%s не отдаёт это поле"), name)
	case "backend_unavailable":
		return fmt.Sprintf(tr("%s is not responding", "%s не отвечает"), name)
	}
	return ""
}

func call(req proto.Request, timeout time.Duration) (*proto.Response, error) {
	sock, err := proto.SocketPath()
	if err != nil {
		return nil, err
	}
	r, err := proto.Call(sock, req, timeout)
	if err != nil {
		return nil, fmt.Errorf(tr("broker is not reachable at %s: %v (systemctl --user status dev.mise.secret-brokerd)",
			"брокер не отвечает на %s: %v (systemctl --user status dev.mise.secret-brokerd)"), sock, err)
	}
	if !r.OK {
		return nil, explain(r)
	}
	return r, nil
}

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	var envs, files multi
	fs.Var(&envs, "env", "NAME=sb://item/field (repeatable)")
	fs.Var(&files, "env-file", "file with NAME=sb://item/field lines")
	reason := fs.String("reason", "", "why (shown in the window as unverified)")
	fs.Parse(args)
	cmd := fs.Args()
	if len(cmd) == 0 {
		return errors.New(tr("nothing to run: sb run ... -- command", "нечего запускать: sb run ... -- команда"))
	}
	var pairs []ref.EnvPair
	for _, e := range envs {
		p, err := ref.ParseEnvPair(e)
		if err != nil {
			return err
		}
		pairs = append(pairs, p)
	}
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			return err
		}
		ps, err := ref.ParseEnvFile(fh)
		fh.Close()
		if err != nil {
			return fmt.Errorf("%s: %v", f, err)
		}
		pairs = append(pairs, ps...)
	}
	path, err := exec.LookPath(cmd[0])
	if err != nil {
		return err
	}
	env := os.Environ()
	if len(pairs) > 0 {
		var refs []string
		for _, p := range pairs {
			refs = append(refs, p.Ref.String())
		}
		r, err := call(proto.Request{Op: proto.OpGet, Refs: refs, Delivery: "env", Command: cmd, Reason: *reason}, 0)
		if err != nil {
			return err
		}
		for _, p := range pairs {
			env = setEnv(env, p.Name, r.Values[p.Ref.String()])
		}
	}
	// exec: значения живут только в окружении команды (тот же pid), sb не остаётся посредником
	return syscall.Exec(path, cmd, env)
}

func setEnv(env []string, name, val string) []string {
	out := env[:0:0]
	for _, kv := range env {
		if !strings.HasPrefix(kv, name+"=") {
			out = append(out, kv)
		}
	}
	return append(out, name+"="+val)
}

func cmdGet(args []string) error {
	fs := flag.NewFlagSet("get", flag.ExitOnError)
	reason := fs.String("reason", "", "why")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New("sb get sb://item/field")
	}
	r0, err := ref.Parse(fs.Arg(0))
	if err != nil {
		return err
	}
	r, err := call(proto.Request{Op: proto.OpGet, Refs: []string{r0.String()}, Delivery: "stdout", Reason: *reason,
		Command: []string{"sb", "get", r0.String()}}, 0)
	if err != nil {
		return err
	}
	fmt.Println(r.Values[r0.String()])
	return nil
}

func cmdStatus() error {
	r, err := call(proto.Request{Op: proto.OpStatus}, 10*time.Second)
	if err != nil {
		return err
	}
	var st struct {
		Socket   string `json:"socket"`
		Config   string `json:"config"`
		Audit    string `json:"audit"`
		Backends []struct{ Name, State, Detail string }
		Pending  int `json:"pending"`
		Grants   []struct {
			Who       string `json:"who"`
			Item      string `json:"item"`
			Field     string `json:"field"`
			ExpiresIn int    `json:"expires_in_s"`
		} `json:"grants"`
		Items []string `json:"items"`
	}
	json.Unmarshal(r.Status, &st)
	fmt.Printf(tr("broker:   running (%s)\nconfig:   %s\njournal:  %s\n", "брокер:   работает (%s)\nконфиг:   %s\nжурнал:   %s\n"), st.Socket, st.Config, st.Audit)
	for _, b := range st.Backends {
		fmt.Printf("%-9s %s %s\n", b.Name+":", b.State, b.Detail)
	}
	fmt.Printf(tr("items:    %s\nwaiting:  %d\n", "записи:   %s\nждут:     %d\n"), strings.Join(st.Items, ", "), st.Pending)
	for _, g := range st.Grants {
		fmt.Printf(tr("granted:  %s → %s/%s, %d min left\n", "разрешено: %s → %s/%s, ещё %d мин\n"), g.Who, g.Item, g.Field, (g.ExpiresIn+59)/60)
	}
	return nil
}

func cmdLog(args []string) error {
	fs := flag.NewFlagSet("log", flag.ExitOnError)
	n := fs.Int("n", 20, "entries")
	fs.Parse(args)
	es, err := audit.Tail(auditPath(), *n)
	if err != nil {
		return err
	}
	for _, e := range es {
		var refs []string
		for _, r := range e.Refs {
			refs = append(refs, r.Item+"/"+r.Field)
		}
		where := e.Cwd
		if h := home(); strings.HasPrefix(where, h) {
			where = "~" + strings.TrimPrefix(where, h)
		}
		line := fmt.Sprintf("%s  %-14s %-12s %-22s %s  %s", e.Time.Local().Format("01-02 15:04:05"), e.Decision, e.Requester,
			strings.Join(refs, ","), e.Delivery, where)
		if e.Error != "" {
			line += "  [" + e.Error + "]"
		}
		fmt.Println(line)
	}
	return nil
}

func cmdCheck() error {
	c, err := policy.Load(cfgDir(), home())
	if err != nil {
		return err
	}
	fmt.Printf(tr("ok: %d requesters, %d rules, %d items\n", "ок: %d запросчиков, %d правил, %d записей\n"),
		len(c.Policy.Requesters), len(c.Policy.Rules), len(c.Items))
	return nil
}

func cmdDaemon() error {
	log.SetFlags(0) // время ставит journald
	sock, err := proto.SocketPath()
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	self, _ = filepath.EvalSymlinks(self)
	if _, err := policy.Load(cfgDir(), home()); err != nil {
		log.Printf("конфиг с ошибкой (запросы будут отклоняться, пока не исправишь): %v", err)
	}
	lg, err := audit.Open(auditPath())
	if err != nil {
		return err
	}
	l, err := broker.Listen(sock)
	if err != nil {
		return err
	}
	s := &broker.Server{Socket: sock, CfgDir: cfgDir(), Home: home(), ProcRoot: "/proc", SelfExe: self, Audit: lg,
		ShowDelay: 400 * time.Millisecond}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() { <-sig; l.Close() }()
	log.Printf("secret-brokerd %s: %s, конфиг %s", BuildID, sock, cfgDir())
	return s.Serve(l)
}

func cmdApprover(args []string) error {
	if len(args) == 0 {
		return errors.New("sb approver pending|show [id]|decide <id> <decision> <token>")
	}
	var req proto.Request
	switch args[0] {
	case "pending":
		req = proto.Request{Op: proto.OpPending}
	case "show":
		req = proto.Request{Op: proto.OpShow}
		if len(args) > 1 {
			req.ID = args[1]
		}
	case "decide":
		// ключ окна брокер передал панели при открытии (panel-open … <id>:<ключ>)
		if len(args) != 4 {
			return errors.New("sb approver decide <id> allow_once|allow_ttl|deny <token>")
		}
		req = proto.Request{Op: proto.OpDecide, ID: args[1], Decision: args[2], Token: args[3]}
	default:
		return errors.New("sb approver pending|show|decide")
	}
	r, err := call(req, 10*time.Second)
	if err != nil {
		return err
	}
	switch {
	case r.Summary != nil:
		os.Stdout.Write(append(r.Summary, '\n'))
	case r.Pending != nil:
		os.Stdout.Write(append(r.Pending, '\n'))
	default:
		fmt.Println(`{"ok":true}`)
	}
	return nil
}
