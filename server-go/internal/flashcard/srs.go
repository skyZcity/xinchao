package flashcard

import "github.com/xinchao/server-go/internal/srs"

// SM2Schedule is a backward-compatible wrapper around the shared SM-2
// implementation in internal/srs. The flashcard repository inlines the
// equivalent SQL for the atomic single-round-trip upsert; this function is
// used by the flashcard service and tests.
func SM2Schedule(quality int, prevEaseFactor float64, prevInterval, prevRepetitions int) (float64, int, int) {
	r := srs.SM2Schedule(quality, prevEaseFactor, prevInterval, prevRepetitions)
	return r.EaseFactor, r.Interval, r.Repetitions
}
