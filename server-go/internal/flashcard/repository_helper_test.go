package flashcard

import "testing"

// joinStrings is an unexported helper used by BatchSeedCards to build the
// multi-row VALUES clause. These cases guard against regressions in the
// empty-slice and single/multi-element behaviour that would otherwise produce
// malformed SQL.
func TestJoinStrings(t *testing.T) {
	if got := joinStrings(nil, ", "); got != "" {
		t.Errorf("joinStrings(nil) = %q, want empty", got)
	}
	if got := joinStrings([]string{}, ", "); got != "" {
		t.Errorf("joinStrings([]) = %q, want empty", got)
	}
	if got := joinStrings([]string{"a"}, ", "); got != "a" {
		t.Errorf("joinStrings([a]) = %q, want a", got)
	}
	if got := joinStrings([]string{"a", "b", "c"}, ", "); got != "a, b, c" {
		t.Errorf("joinStrings([a,b,c]) = %q, want 'a, b, c'", got)
	}
	if got := joinStrings([]string{"?", "?"}, ", "); got != "?, ?" {
		t.Errorf("joinStrings([?,?]) = %q, want '?, ?'", got)
	}
}
