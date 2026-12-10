// Package policy — items.toml (логическое имя → бэкенд) и policy.toml (кто × что → решение).
//
// Механизм отдельно от политики: брокер ничего не решает сам, всё — первое совпавшее правило.
package policy

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"dotfox.dev/secret-broker/internal/backend"
	"dotfox.dev/secret-broker/internal/peer"
)

// Действия правила.
const (
	Allow = "allow" // без вопроса
	Ask   = "ask"   // окно одобрения
	Deny  = "deny"  // отказ без вопроса
)

// Duration — длительность в TOML строкой: "15m", "60s".
type Duration struct{ time.Duration }

func (d *Duration) UnmarshalText(b []byte) error {
	v, err := time.ParseDuration(string(b))
	if err != nil {
		return err
	}
	if v < 0 {
		return errors.New("длительность меньше нуля")
	}
	d.Duration = v
	return nil
}

// Item — запись из items.toml.
type Item struct {
	Name   string   `toml:"-"`
	Ref    string   `toml:"ref"`    // <схема>://<запись в менеджере>; схему обслуживает драйвер из [backends.*]
	Fields []string `toml:"fields"` // какие поля можно просить; пусто — любые
	Labels []string `toml:"labels"`
	Title  string   `toml:"title"` // как показать в окне; пусто — имя
	Match  []string `toml:"match"` // подсказки для Quick fill (фаза 2), сейчас только хранятся
}

// Backend — схема ссылки (часть до «://»).
func (it *Item) Backend() string {
	s, _, _ := strings.Cut(it.Ref, "://")
	return s
}

// Target — часть ссылки после схемы.
func (it *Item) Target() string {
	_, t, _ := strings.Cut(it.Ref, "://")
	return t
}

func (it *Item) AllowsField(f string) bool {
	return len(it.Fields) == 0 || slices.Contains(it.Fields, f)
}

type itemsFile struct {
	Items map[string]*Item `toml:"items"`
}

// Requester — «кто просит»: правило узнавания процесса в цепочке.
type Requester struct {
	Name  string   `toml:"name"`
	Title string   `toml:"title"` // имя для окна: «Claude Code», «make secrets»
	Kind  string   `toml:"kind"`  // agent | tool | human | remote
	Icon  string   `toml:"icon"`  // значок в окне: desktop-entry или имя значка темы; пусто — глиф
	Exe   []string `toml:"exe"`   // маски пути бинарника (~, *, **)
	Argv  []string `toml:"argv"`  // маски всей командной строки того же процесса (* — что угодно)
}

// Rule — правило: первое совпавшее выигрывает.
type Rule struct {
	Requesters  []string  `toml:"requesters"` // имя, kind:<вид>, *
	Items       []string  `toml:"items"`      // имя, label:<метка>, *
	Action      string    `toml:"action"`
	GrantTTL    *Duration `toml:"grant_ttl"`
	AllowStdout *bool     `toml:"allow_stdout"`
	Note        string    `toml:"note"`
}

type Defaults struct {
	Action string `toml:"action"`
	// «Не спрашивать снова в этом терминале»: разрешение живёт, пока им пользуются (каждое
	// использование продлевает на grant_ttl), но не дольше grant_max и не дольше вкладки терминала —
	// как авторизация 1Password CLI (10 минут без использования, 12 часов максимум).
	GrantTTL    Duration `toml:"grant_ttl"`
	GrantMax    Duration `toml:"grant_max"`
	Timeout     Duration `toml:"timeout"`
	AllowStdout bool     `toml:"allow_stdout"`
	// Экран заблокирован — окна не видно: таймер стоит, запрос ждёт разблокировки, но не дольше этого.
	LockedWait Duration `toml:"locked_wait"`
}

type Approver struct {
	// Кому можно отвечать на запросы: в цепочке процесса-ответчика должен быть один из этих exe.
	Exe []string `toml:"exe"`
	// Как показать окно: команда + «<id>:<токен>» последним аргументом. Закрыть — CloseCommand.
	OpenCommand  []string `toml:"open_command"`
	CloseCommand []string `toml:"close_command"`
	// Окно без захвата клавиатуры — когда окно запросчика не в фокусе (человек занят другим).
	// Пусто — всегда OpenCommand.
	OpenQuietCommand  []string `toml:"open_quiet_command"`
	CloseQuietCommand []string `toml:"close_quiet_command"`
	// Какое окно в фокусе: команда печатает JSON с полем "pid" (niri msg --json focused-window).
	// Пусто — фокус не проверяем, окно всегда OpenCommand.
	FocusCommand []string `toml:"focus_command"`
	// Запрос отклонён, потому что никто не ответил: команда + сводка запроса (JSON) последним
	// аргументом — один раз на окно. Пусто — молча. ~ в начале пути — домашняя папка.
	ExpiredCommand []string `toml:"expired_command"`
}

type Policy struct {
	Defaults   Defaults    `toml:"defaults"`
	Requesters []Requester `toml:"requesters"`
	Rules      []Rule      `toml:"rules"`
	Approver   Approver    `toml:"approver"`
	// Backends — [backends.<драйвер>]: какие менеджеры паролей подняты на этой машине. Общие ключи
	// (scheme, name, icon, unlock) разбирает ядро, остальные — драйвер.
	Backends map[string]toml.Primitive `toml:"backends"`
}

// backendCommon — ключи секции бэкенда, общие для всех драйверов.
type backendCommon struct {
	Scheme string `toml:"scheme"` // схема ссылок в items.toml; пусто — схема драйвера
	backend.Info
}

// Config — всё вместе.
type Config struct {
	Policy Policy
	Items  map[string]*Item
	Home   string
	// Backends — поднятые бэкенды по схеме ссылки (схема → экземпляр драйвера).
	Backends map[string]backend.Backend
}

// Load читает policy.toml и items.toml из dir. Неизвестные ключи — ошибка (опечатка в политике
// не должна молча ослабить её).
func Load(dir, home string) (*Config, error) {
	c := &Config{Home: home}
	md, err := toml.DecodeFile(filepath.Join(dir, "policy.toml"), &c.Policy)
	if err != nil {
		return nil, fmt.Errorf("policy.toml: %w", err)
	}
	if err := c.loadBackends(md); err != nil {
		return nil, err
	}
	if u := md.Undecoded(); len(u) > 0 {
		return nil, fmt.Errorf("policy.toml: неизвестные ключи %v", u)
	}
	var itf itemsFile
	md, err = toml.DecodeFile(filepath.Join(dir, "items.toml"), &itf)
	if err != nil {
		return nil, fmt.Errorf("items.toml: %w", err)
	}
	if u := md.Undecoded(); len(u) > 0 {
		return nil, fmt.Errorf("items.toml: неизвестные ключи %v", u)
	}
	c.Items = itf.Items
	if c.Items == nil {
		c.Items = map[string]*Item{}
	}
	return c, c.validate()
}

// loadBackends поднимает каждый [backends.<драйвер>] через реестр драйверов.
func (c *Config) loadBackends(md toml.MetaData) error {
	c.Backends = map[string]backend.Backend{}
	names := make([]string, 0, len(c.Policy.Backends))
	for n := range c.Policy.Backends {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, name := range names {
		prim := c.Policy.Backends[name]
		d, ok := backend.Lookup(name)
		if !ok {
			return fmt.Errorf("policy.toml: [backends.%s]: нет такого драйвера (есть: %s)", name, strings.Join(backend.Drivers(), ", "))
		}
		var com backendCommon
		if err := md.PrimitiveDecode(prim, &com); err != nil {
			return fmt.Errorf("policy.toml: [backends.%s]: %w", name, err)
		}
		scheme := com.Scheme
		if scheme == "" {
			scheme = d.Scheme
		}
		if _, dup := c.Backends[scheme]; dup {
			return fmt.Errorf("policy.toml: [backends.%s]: схема %s:// уже занята другим бэкендом", name, scheme)
		}
		be, err := d.New(d.Info.Merge(com.Info), func(v any) error { return md.PrimitiveDecode(prim, v) })
		if err != nil {
			return fmt.Errorf("policy.toml: [backends.%s]: %w", name, err)
		}
		c.Backends[scheme] = be
	}
	return nil
}

var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

func validAction(a string) bool { return a == Allow || a == Ask || a == Deny }

func (c *Config) validate() error {
	p := &c.Policy
	if p.Defaults.Action == "" {
		p.Defaults.Action = Ask
	}
	if !validAction(p.Defaults.Action) {
		return fmt.Errorf("policy.toml: defaults.action %q: нужно allow, ask или deny", p.Defaults.Action)
	}
	if p.Defaults.GrantTTL.Duration == 0 {
		p.Defaults.GrantTTL.Duration = 10 * time.Minute
	}
	if p.Defaults.GrantMax.Duration == 0 {
		p.Defaults.GrantMax.Duration = 12 * time.Hour
	}
	if p.Defaults.Timeout.Duration == 0 {
		p.Defaults.Timeout.Duration = 5 * time.Minute
	}
	if p.Defaults.LockedWait.Duration == 0 {
		p.Defaults.LockedWait.Duration = 30 * time.Minute
	}
	names := map[string]bool{}
	for i, r := range p.Requesters {
		if !nameRe.MatchString(r.Name) || names[r.Name] {
			return fmt.Errorf("policy.toml: requesters[%d]: имя %q пустое, неверное или повторяется", i, r.Name)
		}
		names[r.Name] = true
		if len(r.Exe) == 0 {
			return fmt.Errorf("policy.toml: requesters %q: нужен exe", r.Name)
		}
	}
	for i, r := range p.Rules {
		if !validAction(r.Action) {
			return fmt.Errorf("policy.toml: rules[%d]: action %q: нужно allow, ask или deny", i, r.Action)
		}
		if len(r.Requesters) == 0 || len(r.Items) == 0 {
			return fmt.Errorf("policy.toml: rules[%d]: нужны requesters и items", i)
		}
		for _, s := range r.Requesters {
			if s != "*" && !strings.HasPrefix(s, "kind:") && !names[s] {
				return fmt.Errorf("policy.toml: rules[%d]: нет requester %q", i, s)
			}
		}
		for _, s := range r.Items {
			if s != "*" && !strings.HasPrefix(s, "label:") && c.Items[s] == nil {
				return fmt.Errorf("policy.toml: rules[%d]: нет записи %q в items.toml", i, s)
			}
		}
	}
	for name, it := range c.Items {
		if !nameRe.MatchString(name) {
			return fmt.Errorf("items.toml: имя записи %q: строчные латинские буквы, цифры, . _ -", name)
		}
		it.Name = name
		if c.Backends[it.Backend()] == nil {
			schemes := make([]string, 0, len(c.Backends))
			for s := range c.Backends {
				schemes = append(schemes, s+"://")
			}
			slices.Sort(schemes)
			return fmt.Errorf("items.toml: %s: ref %q — нет бэкенда для этой схемы в policy.toml [backends.*] (есть: %s)",
				name, it.Ref, strings.Join(schemes, ", "))
		}
	}
	return nil
}

// Who — кто просит: совпавший requester или «неизвестный», и процесс, по которому узнали.
type Who struct {
	Name     string       `json:"name"`
	Title    string       `json:"title"`
	Kind     string       `json:"kind"`
	Known    bool         `json:"known"`
	Icon     string       `json:"icon,omitempty"`
	Process  peer.Process `json:"process"`
	ViaSSH   bool         `json:"via_ssh"`
	Terminal string       `json:"terminal"` // эмулятор терминала в цепочке (ghostty), если есть
}

var sshExe = []string{"/usr/sbin/sshd", "/usr/lib/openssh/sshd-session", "/usr/lib/openssh/sshd-auth"}

// IsSSHD — процесс sshd. У sshd-session exe не прочитать (процесс не dumpable) — тогда по comm из stat.
func IsSSHD(p peer.Process) bool {
	return slices.Contains(sshExe, p.ExePath()) || (p.Exe == "" && (p.Comm == "sshd" || p.Comm == "sshd-session"))
}

// Identify ищет requester по цепочке, начиная с ближайшего к клиенту предка (chain[0] — сам sb,
// его не смотрим). Ближайший совпавший выигрывает: claude, запущенный по ssh, — это claude.
func (c *Config) Identify(chain []peer.Process) Who {
	w := Who{Name: "unknown", Kind: "unknown"}
	for _, p := range chain {
		if IsSSHD(p) {
			w.ViaSSH = true
		}
		if base := filepath.Base(p.ExePath()); w.Terminal == "" && slices.Contains([]string{"ghostty", "kitty", "foot", "alacritty"}, base) {
			w.Terminal = base
		}
	}
	if len(chain) > 1 {
		w.Process = chain[1]
	}
	for _, p := range chain[min(1, len(chain)):] {
		for _, r := range c.Policy.Requesters {
			if c.matchRequester(r, p) {
				w.Name, w.Title, w.Kind, w.Known, w.Icon, w.Process = r.Name, r.Title, r.Kind, true, r.Icon, p
				if w.Title == "" {
					w.Title = r.Name
				}
				return w
			}
		}
	}
	if w.ViaSSH {
		w.Kind = "remote"
	}
	return w
}

func (c *Config) matchRequester(r Requester, p peer.Process) bool {
	exeOK := false
	for _, g := range r.Exe {
		if globPath(expandHome(g, c.Home), p.ExePath()) {
			exeOK = true
			break
		}
	}
	if !exeOK {
		return false
	}
	if len(r.Argv) == 0 {
		return true
	}
	line := strings.Join(p.Cmdline, " ")
	for _, g := range r.Argv {
		if globAny(g, line) {
			return true
		}
	}
	return false
}

func expandHome(p, home string) string {
	if p == "~" {
		return home
	}
	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return p
}

// globPath: * — что угодно, кроме «/», ** — что угодно, ? — один символ, кроме «/».
func globPath(pattern, s string) bool {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch ch := pattern[i]; ch {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				b.WriteString(".*")
				i++
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(ch)))
		}
	}
	b.WriteString("$")
	ok, _ := regexp.MatchString(b.String(), s)
	return ok
}

// globAny: * — что угодно, включая «/» и пробелы (для командной строки).
func globAny(pattern, s string) bool {
	parts := strings.Split(pattern, "*")
	for i := range parts {
		parts[i] = regexp.QuoteMeta(parts[i])
	}
	ok, _ := regexp.MatchString("^"+strings.Join(parts, ".*")+"$", s)
	return ok
}

// Decision — что делать с одной записью.
type Decision struct {
	Action      string        `json:"action"`
	Rule        string        `json:"rule"` // «rules[2]: заметка» или «defaults»
	GrantTTL    time.Duration `json:"-"`
	AllowStdout bool          `json:"allow_stdout"`
}

// Evaluate — первое правило, совпавшее по (кто, запись).
func (c *Config) Evaluate(w Who, it *Item) Decision {
	d := Decision{
		Action: c.Policy.Defaults.Action, Rule: "defaults",
		GrantTTL: c.Policy.Defaults.GrantTTL.Duration, AllowStdout: c.Policy.Defaults.AllowStdout,
	}
	for i, r := range c.Policy.Rules {
		if !matchList(r.Requesters, w.Name, "kind:"+w.Kind) || !matchItem(r.Items, it) {
			continue
		}
		d.Action = r.Action
		d.Rule = fmt.Sprintf("rules[%d]", i)
		if r.Note != "" {
			d.Rule += ": " + r.Note
		}
		if r.GrantTTL != nil {
			d.GrantTTL = r.GrantTTL.Duration
		}
		if r.AllowStdout != nil {
			d.AllowStdout = *r.AllowStdout
		}
		return d
	}
	return d
}

func matchList(list []string, name, kind string) bool {
	for _, s := range list {
		if s == "*" || s == name || s == kind {
			return true
		}
	}
	return false
}

func matchItem(list []string, it *Item) bool {
	for _, s := range list {
		if s == "*" || s == it.Name {
			return true
		}
		if l, ok := strings.CutPrefix(s, "label:"); ok && slices.Contains(it.Labels, l) {
			return true
		}
	}
	return false
}
