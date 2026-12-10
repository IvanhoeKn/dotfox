package ref

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	ok := map[string]Ref{
		"sb://mihomo-api/password": {"mihomo-api", "password"},
		"sb://keycloak-corp/totp":  {"keycloak-corp", "totp"},
		"sb://a.b_c-1/username":    {"a.b_c-1", "username"},
		"sb://x/fields.API%20key":  {"x", "fields.API key"},
		"sb://x/fields.token":      {"x", "fields.token"},
	}
	for in, want := range ok {
		got, err := Parse(in)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	bad := []string{
		"", "op://Personal/x/password", "sb://", "sb://x", "sb://x/", "sb://X/password",
		"sb://x/secret", "sb://../password", "sb://x/password/extra", "sb://x/fields.", "sb://x/fields.a%2Fb",
	}
	for _, in := range bad {
		if r, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %v, want error", in, r)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	r := Ref{"x", "fields.API key"}
	got, err := Parse(r.String())
	if err != nil || got != r {
		t.Fatalf("round trip: %v %v", got, err)
	}
}

func TestParseEnvPair(t *testing.T) {
	p, err := ParseEnvPair("MIHOMO_API_SECRET=sb://mihomo-api/password")
	if err != nil || p.Name != "MIHOMO_API_SECRET" || p.Ref.Item != "mihomo-api" {
		t.Fatalf("got %v %v", p, err)
	}
	for _, in := range []string{"1X=sb://a/password", "X", "X-Y=sb://a/password", "X=plain"} {
		if _, err := ParseEnvPair(in); err == nil {
			t.Errorf("ParseEnvPair(%q): want error", in)
		}
	}
}

func TestParseEnvFile(t *testing.T) {
	in := `# комментарий
MIHOMO_API_SECRET=sb://mihomo-api/password

export KC_OTP="sb://keycloak-corp/totp"
# OLD=op://Personal/old/password
`
	pairs, err := ParseEnvFile(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 2 || pairs[1].Name != "KC_OTP" || pairs[1].Ref.Field != "totp" {
		t.Fatalf("pairs = %v", pairs)
	}
	// ссылки мимо посредника (схемы конкретных менеджеров) — ошибка, а не тихий пропуск
	for _, in := range []string{"X=garbage\n", "OLD=op://Personal/old/password\n", "B=bw://item\n"} {
		if _, err := ParseEnvFile(strings.NewReader(in)); err == nil {
			t.Fatalf("%q: want error", in)
		}
	}
}
