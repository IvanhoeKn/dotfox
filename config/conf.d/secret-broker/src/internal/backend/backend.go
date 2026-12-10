// Package backend — откуда брать значения. Ядро посредника не знает, какой менеджер паролей за
// записью: items.toml говорит схему ссылки (`<схема>://…`), policy.toml — какой драйвер её обслуживает
// и как его показать человеку. Всё про конкретный продукт живёт в его драйвере (как драйверы
// database/sql): переход на другой менеджер — новый драйвер, новая секция [backends.<драйвер>] и новые
// ссылки; ядро, окна и уведомления не меняются.
package backend

import (
	"context"
	"errors"
	"slices"
	"sync"
)

// Ошибки, которые клиент должен понимать без чтения журнала. Причину по-человечески пишет драйвер
// в тексте ошибки; ядро смотрит только на код.
var (
	ErrLocked           = errors.New("vault_locked")        // сейф закрыт — открыть (как — Info.Unlock)
	ErrFieldUnavailable = errors.New("field_unavailable")   // поле есть, но менеджер его не отдаёт (тариф, тип записи)
	ErrNotFound         = errors.New("not_found")           // нет записи или поля
	ErrAmbiguous        = errors.New("ambiguous")           // несколько записей с таким именем — нужен ID
	ErrUnavailable      = errors.New("backend_unavailable") // менеджер не отвечает
)

// Codes — все коды ошибок бэкендов (для перевода ошибки в ответ клиенту).
var Codes = []error{ErrLocked, ErrFieldUnavailable, ErrNotFound, ErrAmbiguous, ErrUnavailable}

// Info — как показать бэкенд человеку: имя и значок в окне, sb status, уведомлениях, и как открыть
// сейф. По умолчанию — от драйвера, переопределяется в policy.toml (это настройка машины).
type Info struct {
	Name   string            `json:"name" toml:"name"`
	Icon   string            `json:"icon,omitempty" toml:"icon"`     // desktop-entry или имя значка темы; пусто — глиф «замок»
	Unlock map[string]string `json:"unlock,omitempty" toml:"unlock"` // язык (ru, en) → как открыть сейф
}

// Status — состояние бэкенда для `sb status` и для проверки до показа окна. Name и Icon ставит ядро
// из Info.
type Status struct {
	Name   string `json:"name"`
	Icon   string `json:"icon,omitempty"`
	State  string `json:"state"` // unlocked | locked | unauthenticated | unavailable | ok
	Detail string `json:"detail,omitempty"`
}

// Ready — можно ли сейчас что-то достать (иначе не беспокоим окном зря).
func (s Status) Ready() bool { return s.State == "unlocked" || s.State == "ok" }

// Backend — один менеджер паролей (экземпляр драйвера с настройками машины).
type Backend interface {
	Info() Info
	// Get возвращает значение поля записи target. Значение не логируется нигде.
	Get(ctx context.Context, target, field string) (string, error)
	Status(ctx context.Context) Status
}

// Driver — реализация одного менеджера. New получает Info (умолчания драйвера, поверх — policy.toml)
// и decode — разобрать свои ключи секции [backends.<драйвер>] (неизвестный ключ — ошибка).
type Driver struct {
	Scheme string // схема ссылок в items.toml по умолчанию
	Info   Info
	New    func(info Info, decode func(any) error) (Backend, error)
}

var (
	mu      sync.RWMutex
	drivers = map[string]Driver{}
)

// Register добавляет драйвер (из init() его файла).
func Register(name string, d Driver) {
	mu.Lock()
	defer mu.Unlock()
	drivers[name] = d
}

// Lookup — драйвер по имени секции [backends.<имя>].
func Lookup(name string) (Driver, bool) {
	mu.RLock()
	defer mu.RUnlock()
	d, ok := drivers[name]
	return d, ok
}

// Drivers — имена всех драйверов (для сообщений об ошибке).
func Drivers() []string {
	mu.RLock()
	defer mu.RUnlock()
	var n []string
	for k := range drivers {
		n = append(n, k)
	}
	slices.Sort(n)
	return n
}

// Merge — умолчания драйвера, поверх — непустые значения из настроек.
func (d Info) Merge(o Info) Info {
	if o.Name != "" {
		d.Name = o.Name
	}
	if o.Icon != "" {
		d.Icon = o.Icon
	}
	if len(o.Unlock) > 0 {
		d.Unlock = o.Unlock
	}
	return d
}
