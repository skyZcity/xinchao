package flashcard

import "math"

// SM2Schedule implements the SuperMemo 2 algorithm.
//
// quality: 0 (complete blackout) to 5 (perfect recall).
// Returns the new ease factor, interval in days, and repetition count.
//
// When quality < 3 (forgotten), the card resets to interval 1 day and
// repetitions 0, with a slightly decreased ease factor.
// When quality >= 3 (remembered), the interval grows according to the
// SM-2 formula and ease factor adjusts based on response quality.
func SM2Schedule(quality int, prevEaseFactor float64, prevInterval int, prevRepetitions int) (float64, int, int) {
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
		return ef, 1, 0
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

	return ef, interval, prevRepetitions + 1
}
