// Package proto — протокол сокета: один JSON-запрос строкой, один JSON-ответ строкой.
package proto

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"
)

// Операции.
const (
	OpGet     = "get"     // дать значения (sb run / sb get)
	OpStatus  = "status"  // состояние брокера и бэкендов
	OpPending = "pending" // ответчик: список ожидающих запросов
	OpShow    = "show"    // ответчик: подробности одного запроса
	OpDecide  = "decide"  // ответчик: решение
)

// Решения из окна.
const (
	AllowOnce = "allow_once"
	AllowTTL  = "allow_ttl"
	Deny      = "deny"
)

type Request struct {
	Op       string   `json:"op"`
	Refs     []string `json:"refs,omitempty"`     // sb://item/field
	Delivery string   `json:"delivery,omitempty"` // env | stdout
	Command  []string `json:"command,omitempty"`  // что sb запустит (для окна и журнала)
	Reason   string   `json:"reason,omitempty"`   // «зачем» со слов агента
	ID       string   `json:"id,omitempty"`
	Decision string   `json:"decision,omitempty"`
	// Token — одноразовый ключ окна: брокер отдаёт его только тому экземпляру панели, который
	// открыл для этого запроса. Решение без него (или со старым) не принимается.
	Token string `json:"token,omitempty"`
}

type Response struct {
	OK      bool              `json:"ok"`
	Error   string            `json:"error,omitempty"`   // код: denied, timeout, vault_locked, field_unavailable…
	Message string            `json:"message,omitempty"` // подробность для человека (без значений)
	Values  map[string]string `json:"values,omitempty"`  // ключ — ссылка sb://…
	Status  json.RawMessage   `json:"status,omitempty"`
	Pending json.RawMessage   `json:"pending,omitempty"`
	Summary json.RawMessage   `json:"summary,omitempty"`
	// Backend — чей это ответ, если ошибка от менеджера паролей (сейф закрыт и т. п.): клиент пишет
	// «{name} закрыт: {unlock}», не зная, какой это менеджер.
	Backend *BackendInfo `json:"backend,omitempty"`
}

// BackendInfo — имя, значок и как открыть сейф (язык → текст) у менеджера паролей.
type BackendInfo struct {
	Name   string            `json:"name"`
	Icon   string            `json:"icon,omitempty"`
	Unlock map[string]string `json:"unlock,omitempty"`
}

// SocketPath — $XDG_RUNTIME_DIR/secret-broker/sock (или $SB_SOCKET для тестов).
func SocketPath() (string, error) {
	if s := os.Getenv("SB_SOCKET"); s != "" {
		return s, nil
	}
	rt := os.Getenv("XDG_RUNTIME_DIR")
	if rt == "" {
		return "", errors.New("нет XDG_RUNTIME_DIR: брокер живёт в сессии пользователя")
	}
	return filepath.Join(rt, "secret-broker", "sock"), nil
}

// Call — запрос к брокеру. timeout 0 — ждать сколько угодно (окно одобрения).
func Call(sock string, req Request, timeout time.Duration) (*Response, error) {
	c, err := net.Dial("unix", sock)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	if timeout > 0 {
		c.SetDeadline(time.Now().Add(timeout))
	}
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return nil, err
	}
	line, err := bufio.NewReader(c).ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
