// Package peer определяет, кто на том конце unix-сокета: по ядру, а не по словам клиента.
//
// SO_PEERCRED даёт uid и pid, SO_PEERPIDFD (ядро ≥ 6.5) — pidfd того же процесса. Сведения из
// /proc/<pid> читаем ПОСЛЕ получения pidfd и потом проверяем, что процесс жив (pidfd_send_signal
// с сигналом 0): если pid за это время освободился и достался другому процессу, проверка упадёт.
package peer

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// Process — то, что видно о процессе в /proc.
type Process struct {
	PID       int      `json:"pid"`
	PPID      int      `json:"ppid"`
	SID       int      `json:"sid"`
	TTY       int      `json:"tty"`
	StartTime uint64   `json:"start"` // в тиках с загрузки — вместе с pid однозначно называет процесс
	Comm      string   `json:"comm"`
	Exe       string   `json:"exe"`
	Cmdline   []string `json:"cmdline"`
	Cwd       string   `json:"cwd"`
}

// Peer — клиент сокета и цепочка его предков: Chain[0] — сам клиент, дальше родители.
type Peer struct {
	UID   int       `json:"uid"`
	PID   int       `json:"pid"`
	Chain []Process `json:"chain"`
	// Anchor — «вкладка»: лидер сессии клиента (setsid делают шелл во вкладке терминала и sshd).
	// «Не спрашивать снова в этом терминале» привязано к нему: новая вкладка — новый вопрос.
	Anchor Process `json:"anchor"`
}

const (
	soPeerPidfd        = 77  // SO_PEERPIDFD, linux/socket.h
	sysPidfdSendSignal = 424 // pidfd_send_signal, одинаков на всех архитектурах
	maxDepth           = 32
)

// FromConn читает учётные данные пира unix-сокета и его цепочку процессов.
func FromConn(c *net.UnixConn, procRoot string) (*Peer, error) {
	raw, err := c.SyscallConn()
	if err != nil {
		return nil, err
	}
	var cred *syscall.Ucred
	pidfd := -1
	var serr error
	err = raw.Control(func(fd uintptr) {
		cred, serr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
		if serr != nil {
			return
		}
		if v, e := syscall.GetsockoptInt(int(fd), syscall.SOL_SOCKET, soPeerPidfd); e == nil {
			pidfd = v
		}
	})
	if err != nil {
		return nil, err
	}
	if serr != nil {
		return nil, fmt.Errorf("SO_PEERCRED: %w", serr)
	}
	if pidfd >= 0 {
		defer syscall.Close(pidfd)
	}
	p := &Peer{UID: int(cred.Uid), PID: int(cred.Pid)}
	p.Chain = Chain(procRoot, p.PID)
	if len(p.Chain) == 0 {
		return nil, fmt.Errorf("процесс %d уже завершился", p.PID)
	}
	p.Anchor = anchor(procRoot, p.Chain)
	if pidfd >= 0 {
		if err := pidfdAlive(pidfd); err != nil {
			return nil, fmt.Errorf("процесс %d завершился во время проверки: %w", p.PID, err)
		}
	}
	return p, nil
}

func pidfdAlive(pidfd int) error {
	_, _, e := syscall.Syscall6(sysPidfdSendSignal, uintptr(pidfd), 0, 0, 0, 0, 0)
	if e != 0 {
		return e
	}
	return nil
}

// ReadProcess читает /proc/<pid>: stat, exe, cmdline, cwd.
func ReadProcess(procRoot string, pid int) (Process, error) {
	dir := filepath.Join(procRoot, strconv.Itoa(pid))
	stat, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return Process{}, err
	}
	p, err := parseStat(string(stat))
	if err != nil {
		return Process{}, fmt.Errorf("%s/stat: %w", dir, err)
	}
	if exe, err := os.Readlink(filepath.Join(dir, "exe")); err == nil {
		p.Exe = exe
	}
	if cwd, err := os.Readlink(filepath.Join(dir, "cwd")); err == nil {
		p.Cwd = cwd
	}
	if cl, err := os.ReadFile(filepath.Join(dir, "cmdline")); err == nil {
		s := strings.TrimRight(string(cl), "\x00")
		if s != "" {
			p.Cmdline = strings.Split(s, "\x00")
		}
	}
	return p, nil
}

// parseStat разбирает /proc/<pid>/stat. Имя (comm) в скобках может содержать пробелы и «)»,
// поэтому режем по последней «)».
func parseStat(s string) (Process, error) {
	open := strings.IndexByte(s, '(')
	end := strings.LastIndexByte(s, ')')
	if open < 0 || end < open {
		return Process{}, errors.New("нет comm в скобках")
	}
	pid, err := strconv.Atoi(strings.TrimSpace(s[:open]))
	if err != nil {
		return Process{}, err
	}
	f := strings.Fields(s[end+1:])
	// после comm: [0]=state [1]=ppid [2]=pgrp [3]=session [4]=tty_nr … [19]=starttime
	if len(f) < 20 {
		return Process{}, errors.New("мало полей")
	}
	p := Process{PID: pid, Comm: s[open+1 : end]}
	p.PPID, _ = strconv.Atoi(f[1])
	p.SID, _ = strconv.Atoi(f[3])
	p.TTY, _ = strconv.Atoi(f[4])
	p.StartTime, err = strconv.ParseUint(f[19], 10, 64)
	if err != nil {
		return Process{}, err
	}
	return p, nil
}

// Chain возвращает процесс и его предков (до init или maxDepth).
func Chain(procRoot string, pid int) []Process {
	var out []Process
	seen := map[int]bool{}
	for pid > 1 && len(out) < maxDepth && !seen[pid] {
		seen[pid] = true
		p, err := ReadProcess(procRoot, pid)
		if err != nil {
			break
		}
		out = append(out, p)
		pid = p.PPID
	}
	return out
}

// anchor — лидер сессии ближайшего к клиенту процесса, который сам не лидер сессии
// (если `sb` запустили через setsid, берём сессию родителя). Нет такого — родитель клиента.
func anchor(procRoot string, chain []Process) Process {
	for _, p := range chain {
		if p.SID > 1 && p.SID != p.PID {
			for _, q := range chain {
				if q.PID == p.SID {
					return q
				}
			}
			if q, err := ReadProcess(procRoot, p.SID); err == nil {
				return q
			}
		}
	}
	if len(chain) > 1 {
		return chain[1]
	}
	return chain[0]
}

// Getenv — одна переменная из /proc/<pid>/environ (окружение на момент запуска процесса).
// Остальные переменные не возвращаются и не логируются: в окружении бывают секреты.
func Getenv(procRoot string, pid int, name string) string {
	b, err := os.ReadFile(filepath.Join(procRoot, strconv.Itoa(pid), "environ"))
	if err != nil {
		return ""
	}
	for _, kv := range strings.Split(string(b), "\x00") {
		if v, ok := strings.CutPrefix(kv, name+"="); ok {
			return v
		}
	}
	return ""
}

// Exe — путь бинарника без пометки « (deleted)» (бинарник заменили после запуска).
func (p Process) ExePath() string { return strings.TrimSuffix(p.Exe, " (deleted)") }

// Key — pid+starttime: одно и то же значение только у одного процесса за время работы системы.
func (p Process) Key() string { return fmt.Sprintf("%d@%d", p.PID, p.StartTime) }

// Alive — жив ли ещё именно этот процесс (тот же pid с тем же starttime).
func Alive(procRoot string, p Process) bool {
	q, err := ReadProcess(procRoot, p.PID)
	return err == nil && q.StartTime == p.StartTime
}
