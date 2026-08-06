package flashcard

import (
	"fmt"
	"strings"
	"testing"
)

// TestSeedDataQuality validates the pre-built seed decks for:
//   - Within-deck uniqueness: no duplicate FrontText inside the same deck (FAIL).
//   - Cross-deck overlap: the same word across different decks is logged as a
//     warning (not a failure) — thematic decks legitimately share vocabulary
//     (e.g. "doctor" in both Health and Occupations decks reinforces learning).
//   - Completeness: FrontText and BackText must be non-empty.
//   - Coverage: each language meets minimum card count targets.
//   - Pronunciation: cards missing pronunciation are reported (warning).
func TestSeedDataQuality(t *testing.T) {
	decks := GetPrebuiltDecks()
	if len(decks) == 0 {
		t.Fatal("no prebuilt decks found")
	}

	var crossDeckOverlap []string
	var noPron []string
	counts := make(map[string]int)
	deckCounts := make(map[string]int)
	languageFronts := make(map[string]map[string]string) // lang -> front(lower) -> first deck title

	failed := false

	for _, d := range decks {
		if d.Language == "" {
			t.Errorf("deck %q: missing language", d.Title)
			failed = true
		}
		if d.Title == "" {
			t.Errorf("deck: missing title in language %q", d.Language)
			failed = true
		}
		if len(d.Cards) == 0 {
			t.Errorf("deck %q (%s): empty — no cards", d.Title, d.Language)
			failed = true
		}
		deckCounts[d.Language]++

		withinDeck := make(map[string]int)
		if languageFronts[d.Language] == nil {
			languageFronts[d.Language] = make(map[string]string)
		}

		for _, c := range d.Cards {
			ft := strings.TrimSpace(c.FrontText)
			bt := strings.TrimSpace(c.BackText)
			if ft == "" {
				t.Errorf("deck %q: card with empty FrontText", d.Title)
				failed = true
				continue
			}
			if bt == "" {
				t.Errorf("deck %q: card %q has empty BackText", d.Title, ft)
				failed = true
			}

			lk := strings.ToLower(ft)
			withinDeck[lk]++
			if withinDeck[lk] > 1 {
				t.Errorf("within-deck duplicate FrontText %q in deck %q (%s) — same word appears twice in the same deck",
					ft, d.Title, d.Language)
				failed = true
			}

			if firstDeck, ok := languageFronts[d.Language][lk]; ok && firstDeck != d.Title {
				crossDeckOverlap = append(crossDeckOverlap, fmt.Sprintf("%q in %s: %q and %q", ft, d.Language, firstDeck, d.Title))
			} else {
				languageFronts[d.Language][lk] = d.Title
			}

			counts[d.Language]++

			if strings.TrimSpace(c.Pronunciation) == "" {
				noPron = append(noPron, d.Language+":"+d.Title+":"+ft)
			}
		}
	}

	// Coverage targets (minimum).
	targets := map[string]int{"vi": 200, "ja": 300, "en": 200}
	for lang, target := range targets {
		if n := counts[lang]; n < target {
			t.Errorf("lang %s: %d cards, target >= %d (decks: %d)", lang, n, target, deckCounts[lang])
			failed = true
		} else {
			t.Logf("lang %s: %d cards across %d decks (target >= %d) OK", lang, n, deckCounts[lang], target)
		}
	}

	// Cross-deck overlap — warn but don't fail.
	if len(crossDeckOverlap) > 0 {
		t.Logf("cross-deck overlaps (%d, informational): %v", len(crossDeckOverlap), crossDeckOverlap[:min(len(crossDeckOverlap), 5)])
	}

	// Pronunciation gaps — warn but don't fail.
	if len(noPron) > 0 {
		end := len(noPron)
		if end > 10 {
			end = 10
		}
		t.Logf("cards missing pronunciation (%d): %v", len(noPron), noPron[:end])
	}

	var totalUnique int
	for _, fronts := range languageFronts {
		totalUnique += len(fronts)
	}
	t.Logf("total unique cards (per lang): %d", totalUnique)

	if failed {
		t.FailNow()
	}
}
