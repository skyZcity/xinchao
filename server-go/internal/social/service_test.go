package social

import (
	"testing"
	"time"
)

// TestStartOfWeek verifies Monday→Sunday window computation across edge cases.
func TestStartOfWeek(t *testing.T) {
	cases := []struct {
		name     string
		input    time.Time
		wantStart string
		wantEnd   string
	}{
		// Wednesday -> Mon same week .. Sun 23:59:59
		{"wednesday", time.Date(2026, 8, 19, 10, 30, 0, 0, time.UTC), "2026-08-17", "2026-08-23T23:59:59Z"},
		// Monday -> same day .. Sun 23:59:59
		{"monday", time.Date(2026, 8, 17, 0, 0, 0, 0, time.UTC), "2026-08-17", "2026-08-23T23:59:59Z"},
		// Sunday -> previous Mon .. today 23:59:59
		{"sunday", time.Date(2026, 8, 23, 23, 59, 59, 0, time.UTC), "2026-08-17", "2026-08-23T23:59:59Z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, end := StartOfWeek(tc.input)
			if got := start.Format("2006-01-02"); got != tc.wantStart {
				t.Errorf("start = %s, want %s", got, tc.wantStart)
			}
			// end is Sunday 23:59:59 of that week
			if end.Weekday() != time.Sunday {
				t.Errorf("end weekday = %v, want Sunday", end.Weekday())
			}
			if end.Hour() != 23 || end.Minute() != 59 || end.Second() != 59 {
				t.Errorf("end time = %02d:%02d:%02d, want 23:59:59", end.Hour(), end.Minute(), end.Second())
			}
		})
	}
}

// TestValidChallengeTypes ensures all declared challenge types map to real
// LearningStats fields (non-nil function pointers).
func TestValidChallengeTypes(t *testing.T) {
	if len(validChallengeTypes) == 0 {
		t.Fatal("validChallengeTypes is empty")
	}
	for typ, fn := range validChallengeTypes {
		if fn == nil {
			t.Errorf("challenge type %q has nil field extractor", typ)
		}
	}
	// Sanity: known types must exist.
	for _, want := range []string{"send_messages", "learn_vocab", "start_conversation"} {
		if _, ok := validChallengeTypes[want]; !ok {
			t.Errorf("expected challenge type %q not found", want)
		}
	}
}
