// Package srs provides the shared SuperMemo 2 (SM-2) scheduling algorithm
// used by both the flashcard and grammar review systems. Keeping it in a
// standalone package avoids duplicating the interval/ease-factor logic across
// the two domains and gives a single source of truth for the formula.
//
// The repository layer of each domain inlines the equivalent SQL for the
// atomic read-compute-upsert round-trip; this package provides the pure-Go
// reference implementation used by services and tests.
package srs

import "math"

// Result holds the post-review SM-2 state for a single item.
type Result struct {
	EaseFactor  float64
	Interval    int // days until next review
	Repetitions int
}

// SM2Schedule implements the SuperMemo 2 algorithm.
//
// quality: 0 (complete blackout) to 5 (perfect recall).
// prevEaseFactor, prevInterval, prevRepetitions are the item's current SRS
// state; use (2.5, 0, 0) for an item that has never been reviewed.
//
// When quality < 3 (forgotten), the item resets to interval 1 day and
// repetitions 0, with a slightly decreased ease factor.
// When quality >= 3 (remembered), the interval grows according to the
// SM-2 formula and ease factor adjusts based on response quality.
func SM2Schedule(quality int, prevEaseFactor float64, prevInterval, prevRepetitions int) Result {
	if quality < 0 {
		quality = 0
	}
	if quality > 5 {
		quality = 5
	}

	if quality < 3 {
		// Forgotten: reset repetitions, interval to 1 day, decrease ease factor
		ef := prevEaseFactor - 0.2
		if ef < 1.3 {
			ef = 1.3
		}
		return Result{EaseFactor: ef, Interval: 1, Repetitions: 0}
	}

	// Remembered: advance according to SM-2
	ef := prevEaseFactor + (0.1 - float64(5-quality)*(0.08+float64(5-quality)*0.02))
	if ef < 1.3 {
		ef = 1.3
	}

	var interval int
	switch prevRepetitions {
	case 0:
		interval = 1
	case 1:
		interval = 6
	default:
		interval = int(math.Round(float64(prevInterval) * ef))
	}

	return Result{EaseFactor: ef, Interval: interval, Repetitions: prevRepetitions + 1}
}
