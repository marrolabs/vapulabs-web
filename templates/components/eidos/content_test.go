package eidos

import (
	"strings"
	"testing"
)

func TestTokenizeKeepsEveryCharacter(t *testing.T) {
	for i, line := range RequestCode() {
		var b strings.Builder
		for _, tk := range line {
			b.WriteString(tk.Text)
		}
		if b.String() != requestLines[i] {
			t.Errorf("line %d = %q, want %q", i, b.String(), requestLines[i])
		}
	}
}

func TestTokenizeKinds(t *testing.T) {
	got := tokenize(`    "issuer_id": "iss_…",`)
	want := []Token{{"    ", ""}, {`"issuer_id"`, "key"}, {": ", ""}, {`"iss_…"`, "str"}, {",", ""}}
	if len(got) != len(want) {
		t.Fatalf("tokens = %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	first := tokenize(`curl -X POST "https://x" \`)
	if first[0].Kind != "cmd" || first[2].Kind != "flag" {
		t.Errorf("curl line = %#v", first)
	}
}
