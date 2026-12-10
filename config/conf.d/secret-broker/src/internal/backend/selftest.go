package backend

import "context"

// Selftest — драйвер для проверки посредника и окна без сейфа: отдаёт публичные строки, одинаковые у
// всех (секретами не являются). `locked = true` в [backends.selftest] — сейф «закрыт»: так проверяется
// общий путь «сейф закрыт» без настоящего менеджера.
type Selftest struct {
	info   Info
	Locked bool
}

const (
	SelftestValue = "sb-selftest-ok"
	SelftestUser  = "selftest"
	SelftestTOTP  = "000000"
)

func init() {
	Register("selftest", Driver{
		Scheme: "selftest",
		Info:   Info{Name: "Self-test"},
		New: func(info Info, decode func(any) error) (Backend, error) {
			var c struct {
				Locked bool `toml:"locked"`
			}
			if err := decode(&c); err != nil {
				return nil, err
			}
			return &Selftest{info: info, Locked: c.Locked}, nil
		},
	})
}

func (s *Selftest) Info() Info { return s.info }

func (s *Selftest) Get(_ context.Context, _, field string) (string, error) {
	if s.Locked {
		return "", ErrLocked
	}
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

func (s *Selftest) Status(context.Context) Status {
	if s.Locked {
		return Status{State: "locked"}
	}
	return Status{State: "ok"}
}
