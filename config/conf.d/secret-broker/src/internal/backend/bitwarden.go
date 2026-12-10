package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Bitwarden ходит в REST `bw serve` (Vault Management API).
//
// MVP: тот же `bw serve` на 127.0.0.1:8087, что поднимает плагин Noctalia noctalia/bitwarden.
// Пока сейф открыт, его читает любой локальный процесс — это уровень 0 из исследования; брокер
// поверх него даёт окно, правила и журнал, но не изоляцию. Укрепление (фаза 5): свой `bw serve`
// у брокера на unix-сокете/fd под отдельным пользователем.
//
// unix-сокет: `bw serve --hostname unix:///путь` отвечает 403, если в запросе нет
// Host: localhost:8087 (bitwarden/clients#22867, открыт) — поэтому Host ставим явно.
type Bitwarden struct {
	info   Info
	base   string // http://127.0.0.1:8087
	host   string // Host для unix-сокета (#22867), для TCP — пусто
	client *http.Client
}

// Драйвер «bitwarden»: секция [backends.bitwarden] в policy.toml, ссылки bw://<ID или имя> в items.toml.
// Ключи секции: url (адрес bw serve, по умолчанию http://127.0.0.1:8087) + общие name, icon, unlock.
func init() {
	Register("bitwarden", Driver{
		Scheme: "bw",
		Info:   Info{Name: "Bitwarden", Icon: "bitwarden"},
		New: func(info Info, decode func(any) error) (Backend, error) {
			c := struct {
				URL string `toml:"url"`
			}{URL: "http://127.0.0.1:8087"}
			if err := decode(&c); err != nil {
				return nil, err
			}
			b, err := NewBitwarden(c.URL)
			if err != nil {
				return nil, err
			}
			b.info = info
			return b, nil
		},
	})
}

func NewBitwarden(rawURL string) (*Bitwarden, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	tr := &http.Transport{DisableKeepAlives: true, Proxy: nil}
	base := strings.TrimRight(rawURL, "/")
	host := ""
	switch u.Scheme {
	case "http":
		if h := u.Hostname(); h != "127.0.0.1" && h != "localhost" && h != "::1" {
			return nil, fmt.Errorf("bw serve: только локальный адрес, не %q", h)
		}
	case "unix":
		path := u.Path
		tr.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", path)
		}
		base, host = "http://localhost:8087", "localhost:8087" // #22867: этот Host и ожидает bw serve
	default:
		return nil, fmt.Errorf("bw serve: адрес %q — нужен http://127.0.0.1:порт или unix:///путь", rawURL)
	}
	return &Bitwarden{info: Info{Name: "Bitwarden", Icon: "bitwarden"}, base: base, host: host,
		client: &http.Client{Transport: tr, Timeout: 15 * time.Second}}, nil
}

func (b *Bitwarden) Info() Info { return b.info }

type bwResp struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (b *Bitwarden) call(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.base+path, nil)
	if err != nil {
		return err
	}
	if b.host != "" {
		req.Host = b.host
	}
	req.Header.Set("Accept", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var r bwResp
	if err := json.Unmarshal(body, &r); err != nil {
		return fmt.Errorf("%w: ответ не JSON (HTTP %d)", ErrUnavailable, resp.StatusCode)
	}
	if !r.Success {
		return classify(r.Message, resp.StatusCode)
	}
	return json.Unmarshal(r.Data, out)
}

// classify переводит текст ошибки bw в наши коды. Сообщения bw (apps/cli, 2026.11):
// «Vault is locked.», «Premium status is required to use this feature.», «Not found.»,
// «No TOTP available for this login.», «More than one result was found…».
func classify(msg string, code int) error {
	m := strings.ToLower(msg)
	switch {
	case strings.Contains(m, "locked"), strings.Contains(m, "not logged in"), strings.Contains(m, "you are not logged"):
		return fmt.Errorf("%w: %s", ErrLocked, msg)
	case strings.Contains(m, "premium"):
		return fmt.Errorf("%w: для кода нужен Bitwarden Premium (%s)", ErrFieldUnavailable, msg)
	case strings.Contains(m, "not found"), strings.Contains(m, "no totp"):
		return fmt.Errorf("%w: %s", ErrNotFound, msg)
	case strings.Contains(m, "more than one"):
		return fmt.Errorf("%w: %s", ErrAmbiguous, msg)
	}
	return fmt.Errorf("bw serve: HTTP %d: %s", code, msg)
}

func (b *Bitwarden) Status(ctx context.Context) Status {
	var st struct {
		Object   string `json:"object"`
		Template struct {
			Status string `json:"status"`
		} `json:"template"`
	}
	if err := b.call(ctx, "/status", &st); err != nil {
		if errors.Is(err, ErrLocked) {
			return Status{State: "locked"}
		}
		return Status{State: "unavailable", Detail: err.Error()}
	}
	return Status{State: st.Template.Status}
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type bwItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Notes string `json:"notes"`
	Login *struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Uris     []struct {
			URI string `json:"uri"`
		} `json:"uris"`
	} `json:"login"`
	Fields []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"fields"`
}

// resolve: target — ID записи (не повторяется) или точное имя (должно быть единственным).
func (b *Bitwarden) resolve(ctx context.Context, target string) (*bwItem, error) {
	if uuidRe.MatchString(target) {
		var it bwItem
		if err := b.call(ctx, "/object/item/"+url.PathEscape(target), &it); err != nil {
			return nil, err
		}
		return &it, nil
	}
	var list struct {
		Data []bwItem `json:"data"`
	}
	if err := b.call(ctx, "/list/object/items?search="+url.QueryEscape(target), &list); err != nil {
		return nil, err
	}
	var found []bwItem
	for _, it := range list.Data {
		if it.Name == target {
			found = append(found, it)
		}
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("%w: в Bitwarden нет записи с именем %q", ErrNotFound, target)
	case 1:
		return &found[0], nil
	}
	return nil, fmt.Errorf("%w: %d записей с именем %q — укажи ID в items.toml", ErrAmbiguous, len(found), target)
}

func (b *Bitwarden) Get(ctx context.Context, target, field string) (string, error) {
	it, err := b.resolve(ctx, target)
	if err != nil {
		return "", err
	}
	var v string
	switch {
	case field == "totp":
		// код считает bw serve (нужен Premium); seed сами не читаем и не считаем
		var t struct {
			Data string `json:"data"`
		}
		if err := b.call(ctx, "/object/totp/"+url.PathEscape(it.ID), &t); err != nil {
			return "", err
		}
		v = t.Data
	case field == "notes":
		v = it.Notes
	case field == "username" || field == "password" || field == "uri":
		if it.Login == nil {
			return "", fmt.Errorf("%w: у записи нет логина", ErrNotFound)
		}
		switch field {
		case "username":
			v = it.Login.Username
		case "password":
			v = it.Login.Password
		default:
			if len(it.Login.Uris) > 0 {
				v = it.Login.Uris[0].URI
			}
		}
	case strings.HasPrefix(field, "fields."):
		name := strings.TrimPrefix(field, "fields.")
		for _, f := range it.Fields {
			if f.Name == name {
				v = f.Value
				break
			}
		}
	}
	if v == "" {
		return "", fmt.Errorf("%w: поле %s пустое", ErrNotFound, field)
	}
	return v, nil
}
