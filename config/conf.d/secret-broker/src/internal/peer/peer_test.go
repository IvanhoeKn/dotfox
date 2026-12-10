package peer

import (
	"bufio"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParseStat(t *testing.T) {
	// comm со скобкой и пробелом — режем по последней «)»
	s := "4242 (we) ird name) S 100 4242 4200 34817 4242 4194560 0 0 0 0 0 0 0 0 20 0 1 0 987654 1000 100 18446744073709551615"
	p, err := parseStat(s)
	if err != nil {
		t.Fatal(err)
	}
	if p.PID != 4242 || p.Comm != "we) ird name" || p.PPID != 100 || p.SID != 4200 || p.TTY != 34817 || p.StartTime != 987654 {
		t.Fatalf("got %+v", p)
	}
	if _, err := parseStat("garbage"); err == nil {
		t.Fatal("want error")
	}
}

func TestChainSelf(t *testing.T) {
	ch := Chain("/proc", os.Getpid())
	if len(ch) < 2 {
		t.Fatalf("chain too short: %+v", ch)
	}
	exe, _ := os.Executable()
	if ch[0].PID != os.Getpid() || ch[0].ExePath() != exe {
		t.Fatalf("chain[0] = %+v, want exe %s", ch[0], exe)
	}
	if ch[1].PID != os.Getppid() {
		t.Fatalf("chain[1] = %+v, want ppid %d", ch[1], os.Getppid())
	}
	if !Alive("/proc", ch[0]) {
		t.Fatal("self not alive")
	}
	dead := ch[0]
	dead.StartTime++
	if Alive("/proc", dead) {
		t.Fatal("same pid with other starttime must not be alive")
	}
}

// Вспомогательный режим: тестовый бинарник, запущенный как клиент сокета.
func TestMain(m *testing.M) {
	if sock := os.Getenv("PEER_TEST_CONNECT"); sock != "" {
		c, err := net.Dial("unix", sock)
		if err != nil {
			os.Exit(3)
		}
		// ждём, пока сервер прочитает нас, иначе процесс исчезнет раньше проверки
		bufio.NewReader(c).ReadString('\n')
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// Клиент подменил argv[0] на «claude»: личность (exe) всё равно — настоящий бинарник.
func TestFromConnArgv0Spoof(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "s")
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	exe, _ := os.Executable()
	cmd := exec.Command(exe)
	cmd.Args[0] = "claude"
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "PEER_TEST_CONNECT="+sock)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c, err := l.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	p, err := FromConn(c, "/proc")
	c.Write([]byte("\n"))
	c.Close()
	cmd.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if p.PID != cmd.Process.Pid || p.UID != os.Getuid() {
		t.Fatalf("peer = %+v, want pid %d", p, cmd.Process.Pid)
	}
	if p.Chain[0].ExePath() != exe {
		t.Fatalf("exe = %q, want %q", p.Chain[0].Exe, exe)
	}
	if p.Chain[0].Cmdline[0] != "claude" {
		t.Fatalf("cmdline = %v", p.Chain[0].Cmdline)
	}
	if p.Chain[0].Cwd != cmd.Dir {
		t.Fatalf("cwd = %q, want %q", p.Chain[0].Cwd, cmd.Dir)
	}
	if p.Chain[1].PID != os.Getpid() {
		t.Fatalf("parent = %+v, want test process", p.Chain[1])
	}
}
