package backend

import (
	"context"
	"errors"
	"testing"
)

func noKeys(any) error { return nil }

func TestRegistry(t *testing.T) {
	if len(Drivers()) < 2 {
		t.Fatalf("drivers: %v", Drivers())
	}
	for _, name := range Drivers() {
		d, ok := Lookup(name)
		if !ok || d.Scheme == "" || d.Info.Name == "" || d.New == nil {
			t.Fatalf("driver %s: %+v", name, d)
		}
	}
	if _, ok := Lookup("nope"); ok {
		t.Fatal("unknown driver found")
	}
}

func TestInfoMerge(t *testing.T) {
	def := Info{Name: "Vault", Icon: "vault"}
	got := def.Merge(Info{Icon: "custom", Unlock: map[string]string{"ru": "открой"}})
	if got.Name != "Vault" || got.Icon != "custom" || got.Unlock["ru"] != "открой" {
		t.Fatalf("merge: %+v", got)
	}
}

func TestSelftestLocked(t *testing.T) {
	d, _ := Lookup("selftest")
	open, _ := d.New(Info{Name: "S"}, noKeys)
	if v, err := open.Get(context.Background(), "", "password"); err != nil || v != SelftestValue {
		t.Fatalf("open: %v", err)
	}
	locked := &Selftest{info: Info{Name: "S"}, Locked: true}
	if _, err := locked.Get(context.Background(), "", "password"); !errors.Is(err, ErrLocked) {
		t.Fatalf("locked get: %v", err)
	}
	if st := locked.Status(context.Background()); st.Ready() {
		t.Fatal("locked must not be ready")
	}
	if open.Info().Name != "S" {
		t.Fatal("info")
	}
}
