package lessonplan

import (
	"strings"
	"testing"
	"time"
)

func TestQueryNormalizeDefaultsAndCapsLimit(t *testing.T) {
	got := Query{}.Normalize()
	if len(got.Statuses) != 2 || got.Statuses[0] != StatusDraft || got.Statuses[1] != StatusPublished {
		t.Fatalf("statuses default = %v", got.Statuses)
	}
	if got.Limit != DefaultLimit {
		t.Fatalf("limit default = %d", got.Limit)
	}

	capped := Query{Limit: MaxLimit + 50}.Normalize()
	if capped.Limit != MaxLimit {
		t.Fatalf("limit cap = %d, quer %d", capped.Limit, MaxLimit)
	}
}

func TestQueryValidateRejectsInvalidFilters(t *testing.T) {
	cases := []struct {
		name string
		q    Query
	}{
		{"status inválido", Query{Statuses: []Status{"x"}, Limit: 10}},
		{"origin inválido", Query{Origin: Origin("zzz"), Limit: 10}.Normalize()},
		{"year baixo", Query{Year: 1899, Limit: 10}.Normalize()},
		{"year alto", Query{Year: 2201, Limit: 10}.Normalize()},
		{"texto longo", Query{Text: strings.Repeat("a", maxTitleLen+1), Limit: 10}},
		{"limit 0", Query{Limit: 0}},
		{"limit acima", Query{Limit: MaxLimit + 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := c.q.Validate(); CodeOf(err) != CodeValidation {
				t.Fatalf("Validate() = %v, quer validation", err)
			}
		})
	}
	ok := Query{Year: 2026, Limit: 20, Text: "EF09HI03"}.Normalize()
	if err := ok.Validate(); err != nil {
		t.Fatalf("válido rejeitado: %v", err)
	}
}

func TestSearchTokensBNCCAndProseDedup(t *testing.T) {
	q := Query{Text: "EF09HI03, revolução revolução"}
	got := q.SearchTokens()
	if len(got) < 2 || got[0] != "EF09HI03" {
		t.Fatalf("tokens = %v", got)
	}
	seen := map[string]int{}
	for _, tok := range got {
		seen[tok]++
		if seen[tok] > 1 {
			t.Fatalf("duplicata %q em %v", tok, got)
		}
	}
}

func TestLooksLikeBNCCCode(t *testing.T) {
	if !looksLikeBNCCCode("EF09HI03") || !looksLikeBNCCCode("em13mat302") {
		t.Fatal("códigos BNCC deveriam casar")
	}
	if looksLikeBNCCCode("revolução") || looksLikeBNCCCode("EF") || looksLikeBNCCCode("09") {
		t.Fatal("prosa/curtos não deveriam casar")
	}
}

func TestCursorEncodeDecodeRoundTrip(t *testing.T) {
	now := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	enc := Cursor{UpdatedAt: now, ID: "lp_1"}.Encode()
	got, err := DecodeCursor(enc)
	if err != nil || got.ID != "lp_1" || !got.UpdatedAt.Equal(now) {
		t.Fatalf("DecodeCursor = %+v, %v", got, err)
	}
}

func TestDecodeCursorErrors(t *testing.T) {
	if c, err := DecodeCursor(""); c != nil || err != nil {
		t.Fatalf("vazio = %v, %v", c, err)
	}
	if _, err := DecodeCursor("!!!not-b64!!!"); CodeOf(err) != CodeValidation {
		t.Fatalf("malformed = %v", err)
	}
	// JSON válido sem id/u
	incomplete := Cursor{}.Encode()
	if _, err := DecodeCursor(incomplete); CodeOf(err) != CodeValidation {
		t.Fatalf("incomplete = %v", err)
	}
}
