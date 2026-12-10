package main

import (
	"testing"

	"dotfox.dev/secret-broker/internal/proto"
)

// sb не знает, какой менеджер паролей: имя и «как открыть» приходят в ответе брокера.
func TestBackendText(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")
	b := &proto.BackendInfo{Name: "Самопроверка", Unlock: map[string]string{"ru": "открой самопроверку", "en": "open it"}}
	cases := []struct {
		r    proto.Response
		want string
	}{
		{proto.Response{Error: "vault_locked", Backend: b}, "Самопроверка закрыт: открой его (открой самопроверку) и повтори"},
		{proto.Response{Error: "vault_locked", Backend: &proto.BackendInfo{Name: "Vault"}}, "Vault закрыт: открой его и повтори"},
		{proto.Response{Error: "field_unavailable", Backend: b, Message: "x: нужен тариф"}, "Самопроверка не отдаёт это поле (x: нужен тариф)"},
		{proto.Response{Error: "denied"}, "отказано"},
	}
	for _, c := range cases {
		if got := explain(&c.r).Error(); got != c.want {
			t.Errorf("%s: got %q, want %q", c.r.Error, got, c.want)
		}
	}
	t.Setenv("LC_ALL", "en_US.UTF-8")
	if got := explain(&proto.Response{Error: "vault_locked", Backend: b}).Error(); got != "Самопроверка is locked: unlock it (open it) and retry" {
		t.Errorf("en: %q", got)
	}
}
