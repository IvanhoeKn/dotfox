package backend

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// фейковый bw serve: ответы в формате Vault Management API
type fakeBW struct {
	locked     bool
	premium    bool
	strictHost bool // поведение unix-сокета до исправления #22867
}

const itemJSON = `{"id":"11111111-2222-3333-4444-555555555555","name":"mihomo-api","notes":"n",
 "login":{"username":"u","password":"PW-not-real","uris":[{"uri":"http://127.0.0.1:19090"}]},
 "fields":[{"name":"API key","value":"k"}]}`

func (f *fakeBW) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if f.strictHost && r.Host != "localhost:8087" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	fail := func(msg string) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"success":false,"message":%q}`, msg)
	}
	ok := func(data string) { fmt.Fprintf(w, `{"success":true,"data":%s}`, data) }
	switch {
	case r.URL.Path == "/status":
		st := "unlocked"
		if f.locked {
			st = "locked"
		}
		ok(`{"object":"template","template":{"status":"` + st + `"}}`)
	case f.locked:
		fail("Vault is locked.")
	case r.URL.Path == "/list/object/items":
		q := r.URL.Query().Get("search")
		switch q {
		case "mihomo-api":
			ok(`{"object":"list","data":[` + itemJSON + `,{"id":"x","name":"mihomo-api-old"}]}`)
		case "dup":
			ok(`{"object":"list","data":[{"id":"a","name":"dup"},{"id":"b","name":"dup"}]}`)
		default:
			ok(`{"object":"list","data":[]}`)
		}
	case r.URL.Path == "/object/item/11111111-2222-3333-4444-555555555555":
		ok(itemJSON)
	case strings.HasPrefix(r.URL.Path, "/object/totp/"):
		if !f.premium {
			fail("Premium status is required to use this feature.")
			return
		}
		ok(`{"object":"string","data":"123456"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"success":false,"message":"Not found."}`)
	}
}

func newFake(t *testing.T, f *fakeBW) *Bitwarden {
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	b, err := NewBitwarden(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBitwardenFields(t *testing.T) {
	f := &fakeBW{premium: true}
	b := newFake(t, f)
	ctx := context.Background()
	want := map[string]string{
		"password": "PW-not-real", "username": "u", "uri": "http://127.0.0.1:19090",
		"notes": "n", "fields.API key": "k", "totp": "123456",
	}
	for field, v := range want {
		got, err := b.Get(ctx, "mihomo-api", field)
		if err != nil || got != v {
			t.Errorf("%s: got %q, %v", field, got, err)
		}
	}
	if got, err := b.Get(ctx, "11111111-2222-3333-4444-555555555555", "password"); err != nil || got != "PW-not-real" {
		t.Errorf("by id: %q %v", got, err)
	}
	if st := b.Status(ctx); st.State != "unlocked" || !st.Ready() {
		t.Errorf("status %+v", st)
	}
}

func TestBitwardenErrors(t *testing.T) {
	ctx := context.Background()
	b := newFake(t, &fakeBW{})
	if _, err := b.Get(ctx, "mihomo-api", "totp"); !errors.Is(err, ErrFieldUnavailable) || !strings.Contains(err.Error(), "Premium") {
		t.Errorf("totp without premium: %v", err)
	}
	if _, err := b.Get(ctx, "nope", "password"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing: %v", err)
	}
	if _, err := b.Get(ctx, "dup", "password"); !errors.Is(err, ErrAmbiguous) {
		t.Errorf("dup: %v", err)
	}
	if _, err := b.Get(ctx, "mihomo-api", "fields.nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("empty field: %v", err)
	}
	lb := newFake(t, &fakeBW{locked: true})
	if _, err := lb.Get(ctx, "mihomo-api", "password"); !errors.Is(err, ErrLocked) {
		t.Errorf("locked: %v", err)
	}
	if st := lb.Status(ctx); st.State != "locked" || st.Ready() {
		t.Errorf("locked status %+v", st)
	}
	dead, _ := NewBitwarden("http://127.0.0.1:1")
	if _, err := dead.Get(ctx, "x", "password"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("down: %v", err)
	}
}

func TestBitwardenOnlyLocal(t *testing.T) {
	for _, u := range []string{"http://10.0.0.1:8087", "https://vault.example", "ftp://x"} {
		if _, err := NewBitwarden(u); err == nil {
			t.Errorf("%s: want error", u)
		}
	}
}

// bw serve на unix-сокете отвечает 403 без Host: localhost:8087 (#22867) — мы его ставим.
func TestBitwardenUnixHostHeader(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "bw.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: &fakeBW{strictHost: true}}
	go srv.Serve(l)
	t.Cleanup(func() { srv.Close() })
	b, err := NewBitwarden("unix://" + sock)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := b.Get(context.Background(), "mihomo-api", "password"); err != nil || got != "PW-not-real" {
		t.Fatalf("unix: %q %v", got, err)
	}
}

func TestSelftest(t *testing.T) {
	if v, err := (&Selftest{}).Get(context.Background(), "", "password"); err != nil || v != SelftestValue {
		t.Fatal(v, err)
	}
}
