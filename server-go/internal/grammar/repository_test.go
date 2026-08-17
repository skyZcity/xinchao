package grammar

import (
	"testing"
)

func TestLanguageFromGrammarID(t *testing.T) {
	tests := []struct {
		grammarID string
		want      string
	}{
		{"vi-classifier", "vi"},
		{"vi-tense", "vi"},
		{"ja-particles", "ja"},
		{"ja-verb-conjugation", "ja"},
		{"en-present-perfect", "en"},
		{"en", "en"},
		{"x", ""},   // single char — no 2-char prefix available
		{"", ""},
	}
	for _, tt := range tests {
		r := GrammarReview{GrammarID: tt.grammarID}
		if got := r.LanguageFromGrammarID(); got != tt.want {
			t.Errorf("LanguageFromGrammarID(%q) = %q, want %q", tt.grammarID, got, tt.want)
		}
	}
}

func TestGetFiltersByLang(t *testing.T) {
	// Sanity check: Get(lang, id) returns the right point and nil for missing.
	p := Get("vi", "vi-classifier")
	if p == nil {
		t.Fatal("expected vi-classifier to exist")
	}
	if p.Language != "vi" {
		t.Fatalf("expected language=vi, got %s", p.Language)
	}
	if Get("vi", "nonexistent-point") != nil {
		t.Fatal("expected nil for nonexistent grammar point")
	}
}
