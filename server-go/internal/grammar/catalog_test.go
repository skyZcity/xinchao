package grammar

import (
	"testing"
)

func TestGrammarPointCounts(t *testing.T) {
	for _, lang := range []string{"vi", "ja", "en"} {
		points := List(lang)
		if len(points) < 30 {
			t.Fatalf("expected >= 30 grammar points for %s, got %d", lang, len(points))
		}
	}
}

func TestGrammarPointsHaveFields(t *testing.T) {
	for _, lang := range []string{"vi", "ja", "en"} {
		for _, p := range List(lang) {
			if p.ID == "" {
				t.Fatalf("grammar point has empty ID in %s", lang)
			}
			if p.Title == "" {
				t.Fatalf("grammar point %s has empty title", p.ID)
			}
			if p.Explanation == "" {
				t.Fatalf("grammar point %s has empty explanation", p.ID)
			}
			if p.Pattern == "" {
				t.Fatalf("grammar point %s has empty pattern", p.ID)
			}
			if len(p.Examples) == 0 {
				t.Fatalf("grammar point %s has no examples", p.ID)
			}
			for j, ex := range p.Examples {
				if ex.Target == "" {
					t.Fatalf("grammar point %s example %d has empty target", p.ID, j)
				}
				if ex.Chinese == "" {
					t.Fatalf("grammar point %s example %d has empty chinese", p.ID, j)
				}
				if ex.Pinyin == "" {
					t.Fatalf("grammar point %s example %d has empty pinyin", p.ID, j)
				}
			}
		}
	}
}

func TestListFilteredByLevel(t *testing.T) {
	beginner := ListFiltered("vi", "beginner", "")
	if len(beginner) == 0 {
		t.Fatal("expected beginner points for vi")
	}
	for _, p := range beginner {
		if p.Level != "beginner" {
			t.Fatalf("expected beginner only, got %q %q", p.ID, p.Level)
		}
	}

	intermediate := ListFiltered("ja", "intermediate", "")
	for _, p := range intermediate {
		if p.Level != "intermediate" {
			t.Fatalf("expected intermediate only, got %q %q", p.ID, p.Level)
		}
	}
}

func TestListFilteredByTopic(t *testing.T) {
	particles := ListFiltered("ja", "", "particles")
	if len(particles) == 0 {
		t.Fatal("expected particles for ja")
	}
	for _, p := range particles {
		if p.Topic != "particles" {
			t.Fatalf("expected particles only, got %q %q", p.ID, p.Topic)
		}
	}
}

func TestGetValidID(t *testing.T) {
	p := Get("vi", "vi-tense")
	if p == nil {
		t.Fatal("expected vi-tense")
	}
	if p.Title != "时态标记" {
		t.Fatalf("expected 时态标记, got %q", p.Title)
	}
}

func TestGetInvalidID(t *testing.T) {
	p := Get("vi", "nonexistent")
	if p != nil {
		t.Fatal("expected nil for invalid ID")
	}
}

func TestGetUnsupportedLang(t *testing.T) {
	p := Get("fr", "something")
	if p != nil {
		t.Fatal("expected nil for unsupported language")
	}
}

func TestGrammarIDsAreUnique(t *testing.T) {
	for _, lang := range []string{"vi", "ja", "en"} {
		seen := make(map[string]bool)
		for _, p := range List(lang) {
			if seen[p.ID] {
				t.Fatalf("duplicate grammar ID %q in %s", p.ID, lang)
			}
			seen[p.ID] = true
		}
	}
}

func TestAllLanguagesHaveMinimum30Points(t *testing.T) {
	for _, lang := range SupportedLanguages() {
		if len(List(lang)) < 30 {
			t.Fatalf("expected >= 30 grammar points for %s, got %d", lang, len(List(lang)))
		}
	}
}
