// Package backend — откуда брать значения. Брокер не знает, какой менеджер за записью:
// items.toml говорит схему (bw://, selftest://), здесь — реализация схемы.
package backend

import (
	"context"
	"errors"
)

// Ошибки, которые клиент должен понимать без чтения журнала.
var (
	ErrLocked      = errors.New("vault_locked")        // сейф закрыт — открыть Bitwarden
	ErrPremium     = errors.New("premium_required")    // TOTP без Premium
	ErrNotFound    = errors.New("not_found")           // нет записи или поля
	ErrAmbiguous   = errors.New("ambiguous")           // несколько записей с таким именем — нужен ID
	ErrUnavailable = errors.New("backend_unavailable") // bw serve не отвечает
)

// Status — состояние бэкенда для `sb status` и для проверки до показа окна.
type Status struct {
	Name   string `json:"name"`
	State  string `json:"state"` // unlocked | locked | unauthenticated | unavailable | ok
	Detail string `json:"detail,omitempty"`
}

// Backend — один менеджер паролей.
type Backend interface {
	Name() string
	// Get возвращает значение поля записи target. Значение не логируется нигде.
	Get(ctx context.Context, target, field string) (string, error)
	Status(ctx context.Context) Status
}

// Ready — можно ли сейчас что-то достать (иначе не беспокоим окном зря).
func (s Status) Ready() bool { return s.State == "unlocked" || s.State == "ok" }

// Selftest — бэкенд для проверки брокера и окна без сейфа: отдаёт публичные строки,
// одинаковые у всех. Секретами не являются.
type Selftest struct{}

const (
	SelftestValue = "sb-selftest-ok"
	SelftestUser  = "selftest"
	SelftestTOTP  = "000000"
)

func (Selftest) Name() string { return "selftest" }

func (Selftest) Get(_ context.Context, _, field string) (string, error) {
	switch field {
	case "password":
		return SelftestValue, nil
	case "username":
		return SelftestUser, nil
	case "totp":
		return SelftestTOTP, nil
	}
	return "", ErrNotFound
}

func (Selftest) Status(context.Context) Status { return Status{Name: "selftest", State: "ok"} }
