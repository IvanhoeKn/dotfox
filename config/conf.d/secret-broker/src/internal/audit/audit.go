// Package audit — журнал запросов JSONL: кто, что, когда, чем кончилось. БЕЗ значений:
// в Entry просто нет поля под значение.
package audit

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Ref struct {
	Item  string `json:"item"`
	Field string `json:"field"`
}

type Entry struct {
	Time      time.Time `json:"t"`
	ID        string    `json:"id"`
	Requester string    `json:"requester"`
	Kind      string    `json:"kind"`
	Exe       string    `json:"exe"`
	PID       int       `json:"pid"`
	Cwd       string    `json:"cwd"`
	ViaSSH    bool      `json:"via_ssh,omitempty"`
	Command   []string  `json:"command,omitempty"` // что sb собирается запустить (со слов sb)
	Reason    string    `json:"reason,omitempty"`  // «зачем» со слов агента, не проверено
	Refs      []Ref     `json:"refs"`
	Delivery  string    `json:"delivery"`
	Decision  string    `json:"decision"` // allow_policy | allow_grant | allow_once | allow_ttl | deny_* | error
	Rule      string    `json:"rule,omitempty"`
	TTL       int       `json:"ttl_s,omitempty"`
	Error     string    `json:"error,omitempty"`
}

type Log struct {
	mu   sync.Mutex
	path string
}

func Open(path string) (*Log, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()
	return &Log{path: path}, nil
}

func (l *Log) Path() string { return l.path }

func (l *Log) Write(e Entry) error {
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

// Tail — последние n записей (для `sb log`).
func Tail(path string, n int) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var all []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var e Entry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			all = append(all, e)
			if len(all) > n {
				all = all[1:]
			}
		}
	}
	return all, sc.Err()
}
