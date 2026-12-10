package policy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dotfox.dev/secret-broker/internal/backend"
	"dotfox.dev/secret-broker/internal/peer"
)

// testvault — драйвер-заглушка: ядро не должно знать ни одного настоящего менеджера.
type testVault struct {
	info backend.Info
	url  string
}

func (v *testVault) Info() backend.Info { return v.info }
func (v *testVault) Get(context.Context, string, string) (string, error) {
	return "", backend.ErrNotFound
}
func (v *testVault) Status(context.Context) backend.Status { return backend.Status{State: "ok"} }

func init() {
	backend.Register("testvault", backend.Driver{
		Scheme: "tv",
		Info:   backend.Info{Name: "Test Vault", Icon: "test-vault"},
		New: func(info backend.Info, decode func(any) error) (backend.Backend, error) {
			c := struct {
				URL string `toml:"url"`
			}{}
			if err := decode(&c); err != nil {
				return nil, err
			}
			return &testVault{info: info, url: c.URL}, nil
		},
	})
}

const testPolicy = `
[backends.testvault]
url = "x"
unlock = { ru = "открой Test Vault", en = "open Test Vault" }

[backends.selftest]
name = "Самопроверка"

[defaults]
action = "ask"
grant_ttl = "15m"
timeout = "60s"

[[requesters]]
name = "claude-code"
title = "Claude Code"
kind = "agent"
icon = "claude-desktop"
exe = ["~/.local/share/claude/versions/*"]

[[requesters]]
name = "codex"
title = "Codex"
kind = "agent"
exe = ["~/.local/share/mise/installs/node/**/bin/node"]
argv = ["*codex*"]

[[requesters]]
name = "make-secrets"
title = "make secrets"
kind = "tool"
exe = ["/usr/bin/make"]
argv = ["make secrets*"]

[[rules]]
requesters = ["*"]
items = ["label:never-agents"]
action = "deny"
note = "never"

[[rules]]
requesters = ["*"]
items = ["sb-selftest"]
action = "allow"
allow_stdout = true

[[rules]]
requesters = ["kind:agent"]
items = ["keycloak-corp"]
action = "ask"
grant_ttl = "10m"

[[rules]]
requesters = ["make-secrets"]
items = ["*"]
action = "ask"
grant_ttl = "0s"
`

const testItems = `
[items.mihomo-api]
ref = "tv://mihomo-api"
fields = ["password"]

[items.keycloak-corp]
ref = "tv://3f9c0000-0000-0000-0000-00000000e21a"
fields = ["username", "password", "totp"]
labels = ["work"]

[items.bank]
ref = "tv://bank"
labels = ["never-agents"]

[items.sb-selftest]
ref = "selftest://"
`

func load(t *testing.T, pol, items string) (*Config, error) {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "policy.toml"), []byte(pol), 0o600)
	os.WriteFile(filepath.Join(dir, "items.toml"), []byte(items), 0o600)
	return Load(dir, "/home/loom")
}

func mustLoad(t *testing.T) *Config {
	c, err := load(t, testPolicy, testItems)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func proc(pid int, exe string, argv ...string) peer.Process {
	return peer.Process{PID: pid, Exe: exe, Cmdline: argv}
}

func TestIdentify(t *testing.T) {
	c := mustLoad(t)
	sb := proc(10, "/usr/local/bin/sb", "sb", "run")
	cases := []struct {
		chain []peer.Process
		name  string
		kind  string
		ssh   bool
	}{
		{[]peer.Process{sb, proc(9, "/usr/bin/bash", "bash", "-c", "x"), proc(8, "/home/loom/.local/share/claude/versions/2.1.0", "claude"), proc(7, "/usr/bin/zsh"), proc(6, "/usr/bin/ghostty")}, "claude-code", "agent", false},
		// node + argv codex
		{[]peer.Process{sb, proc(9, "/home/loom/.local/share/mise/installs/node/24.1.0/bin/node", "node", "/x/codex", "exec")}, "codex", "agent", false},
		// тот же node без codex в argv — не codex
		{[]peer.Process{sb, proc(9, "/home/loom/.local/share/mise/installs/node/24.1.0/bin/node", "node", "server.js")}, "unknown", "unknown", false},
		// claude по ssh: ближайший совпавший — claude
		{[]peer.Process{sb, proc(9, "/home/loom/.local/share/claude/versions/2.1.0"), proc(8, "/usr/bin/zsh"), proc(7, "/usr/lib/openssh/sshd-session"), proc(6, "/usr/sbin/sshd")}, "claude-code", "agent", true},
		// просто ssh-сессия
		{[]peer.Process{sb, proc(9, "/usr/bin/sh"), proc(8, "/usr/bin/zsh"), proc(7, "/usr/lib/openssh/sshd-session")}, "unknown", "remote", true},
		// так на деле: exe у sshd-session не читается (не dumpable), остаётся comm
		{[]peer.Process{sb, proc(9, "/usr/bin/zsh"), {PID: 7, Comm: "sshd-session"}, {PID: 6, Comm: "sshd"}}, "unknown", "remote", true},
		// comm «sshd» при читаемом exe — не ssh (comm подделывается через prctl, exe — нет)
		{[]peer.Process{sb, {PID: 7, Comm: "sshd", Exe: "/tmp/fake"}}, "unknown", "unknown", false},
		// сам sb не считается: даже если бы его exe совпал с маской
		{[]peer.Process{proc(10, "/usr/bin/make", "make", "secrets")}, "unknown", "unknown", false},
		{[]peer.Process{sb, proc(9, "/usr/bin/sh"), proc(8, "/usr/bin/make", "make", "secrets", "MACHINE=x")}, "make-secrets", "tool", false},
	}
	for i, tc := range cases {
		w := c.Identify(tc.chain)
		if w.Name != tc.name || w.Kind != tc.kind || w.ViaSSH != tc.ssh {
			t.Errorf("case %d: got %s/%s ssh=%v, want %s/%s ssh=%v", i, w.Name, w.Kind, w.ViaSSH, tc.name, tc.kind, tc.ssh)
		}
	}
	w := c.Identify(cases[0].chain)
	if w.Title != "Claude Code" || w.Icon != "claude-desktop" || w.Process.PID != 8 || w.Terminal != "ghostty" {
		t.Errorf("claude: %+v", w)
	}
}

func TestEvaluateFirstMatchWins(t *testing.T) {
	c := mustLoad(t)
	agent := Who{Name: "claude-code", Kind: "agent"}
	tool := Who{Name: "make-secrets", Kind: "tool"}
	unknown := Who{Name: "unknown", Kind: "remote"}

	// deny-лист раньше всех: даже make secrets не получит bank
	if d := c.Evaluate(tool, c.Items["bank"]); d.Action != Deny || !strings.Contains(d.Rule, "never") {
		t.Errorf("bank for make-secrets: %+v", d)
	}
	if d := c.Evaluate(agent, c.Items["sb-selftest"]); d.Action != Allow || !d.AllowStdout {
		t.Errorf("selftest: %+v", d)
	}
	if d := c.Evaluate(agent, c.Items["keycloak-corp"]); d.Action != Ask || d.GrantTTL != 10*time.Minute || d.AllowStdout {
		t.Errorf("keycloak for agent: %+v", d)
	}
	if d := c.Evaluate(tool, c.Items["mihomo-api"]); d.Action != Ask || d.GrantTTL != 0 {
		t.Errorf("mihomo for make: %+v", d)
	}
	// ничего не совпало → defaults: спросить, 15 минут, stdout нельзя
	if d := c.Evaluate(unknown, c.Items["mihomo-api"]); d.Action != Ask || d.Rule != "defaults" || d.GrantTTL != 15*time.Minute || d.AllowStdout {
		t.Errorf("defaults: %+v", d)
	}
}

func TestItemFields(t *testing.T) {
	c := mustLoad(t)
	it := c.Items["mihomo-api"]
	if !it.AllowsField("password") || it.AllowsField("totp") {
		t.Error("mihomo-api fields")
	}
	if !c.Items["bank"].AllowsField("totp") {
		t.Error("empty fields = any")
	}
	if it.Backend() != "tv" || it.Target() != "mihomo-api" {
		t.Errorf("ref split: %s %s", it.Backend(), it.Target())
	}
}

func TestLoadRejects(t *testing.T) {
	bad := map[string][2]string{
		"unknown key":        {testPolicy + "\n[defaults2]\nx=1\n", testItems},
		"typo in rule":       {testPolicy + "\n[[rules]]\nrequesters=[\"*\"]\nitems=[\"*\"]\naction=\"allow\"\nallow_stdut=true\n", testItems},
		"bad action":         {"[[rules]]\nrequesters=[\"*\"]\nitems=[\"*\"]\naction=\"maybe\"\n", testItems},
		"unknown requester":  {"[[rules]]\nrequesters=[\"nobody\"]\nitems=[\"*\"]\naction=\"deny\"\n", testItems},
		"unknown item":       {"[[rules]]\nrequesters=[\"*\"]\nitems=[\"nothing\"]\naction=\"deny\"\n", testItems},
		"bad scheme":         {"", "[items.x]\nref = \"op://Personal/x\"\n"},
		"bad item name":      {"", "[items.X]\nref = \"tv://x\"\n"},
		"unknown driver":     {"[backends.keepass]\n", testItems},
		"driver typo key":    {"[backends.testvault]\nurll = \"x\"\n", "[items.x]\nref = \"tv://x\"\n"},
		"scheme twice":       {"[backends.testvault]\nscheme = \"selftest\"\n[backends.selftest]\n", "[items.x]\nref = \"selftest://\"\n"},
		"no backend for ref": {"[backends.selftest]\n", "[items.x]\nref = \"tv://x\"\n"},
	}
	for name, in := range bad {
		if _, err := load(t, in[0], in[1]); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestGlob(t *testing.T) {
	if !globPath("/a/*/c", "/a/b/c") || globPath("/a/*/c", "/a/b/x/c") || !globPath("/a/**/c", "/a/b/x/c") {
		t.Error("globPath")
	}
	if !globAny("*codex*", "node /usr/lib/codex/bin.js exec") || globAny("make secrets*", "make install") {
		t.Error("globAny")
	}
}

func TestBackendsFromConfig(t *testing.T) {
	c := mustLoad(t)
	tv, ok := c.Backends["tv"].(*testVault)
	if !ok || tv.url != "x" {
		t.Fatalf("testvault: %+v", c.Backends["tv"])
	}
	// имя и значок — умолчания драйвера, подсказка «как открыть» — из policy.toml
	if i := tv.Info(); i.Name != "Test Vault" || i.Icon != "test-vault" || i.Unlock["ru"] != "открой Test Vault" {
		t.Fatalf("testvault info: %+v", i)
	}
	if i := c.Backends["selftest"].Info(); i.Name != "Самопроверка" {
		t.Fatalf("selftest info: %+v", i)
	}
}
