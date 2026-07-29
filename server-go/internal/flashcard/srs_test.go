package flashcard

import (
	"testing"
)

func TestSM2PerfectRecallAdvancesInterval(t *testing.T) {
	// After first perfect recall: interval 1, repetitions 1
	ef1, interval1, reps1 := SM2Schedule(5, 2.5, 0, 0)
	if reps1 != 1 {
		t.Fatalf("expected reps=1, got %d", reps1)
	}
	if ef1 <= 2.5 {
		t.Fatalf("expected ease > 2.5, got %f", ef1)
	}
	if interval1 != 1 {
		t.Fatalf("expected interval=1, got %d", interval1)
	}

	// After second perfect recall: interval 6
	ef2, interval2, reps2 := SM2Schedule(5, ef1, interval1, reps1)
	if reps2 != 2 {
		t.Fatalf("expected reps=2, got %d", reps2)
	}
	if interval2 != 6 {
		t.Fatalf("expected interval=6, got %d", interval2)
	}
	if ef2 <= 2.5 {
		t.Fatalf("expected ease > 2.5, got %f", ef2)
	}

	// After third perfect recall: interval > 6
	ef3, interval3, reps3 := SM2Schedule(5, ef2, interval2, reps2)
	if reps3 != 3 {
		t.Fatalf("expected reps=3, got %d", reps3)
	}
	if interval3 <= 6 {
		t.Fatalf("expected interval > 6, got %d", interval3)
	}
	if ef3 <= 2.5 {
		t.Fatalf("expected ease > 2.5, got %f", ef3)
	}
}

func TestSM2ForgottenResetsInterval(t *testing.T) {
	// Card was well known (reps=5, interval=30, ease=2.5)
	// User completely forgot (quality=0)
	ef, interval, reps := SM2Schedule(0, 2.5, 30, 5)
	if interval != 1 {
		t.Fatalf("expected interval reset to 1, got %d", interval)
	}
	if reps != 0 {
		t.Fatalf("expected reps reset to 0, got %d", reps)
	}
	if ef >= 2.5 {
		t.Fatalf("expected ease < 2.5 after forgetting, got %f", ef)
	}
}

func TestSM2EaseFloor(t *testing.T) {
	// Ease factor should never drop below 1.3
	ef, _, _ := SM2Schedule(0, 1.35, 1, 0)
	if ef != 1.3 {
		t.Fatalf("expected ease floor 1.3, got %f", ef)
	}
}

func TestSM2DecentRecallMaintainsEase(t *testing.T) {
	// quality=4 is "remembered with hesitation" — ease stays near 2.5
	ef, interval, reps := SM2Schedule(4, 2.5, 6, 1)
	if ef < 2.5 {
		t.Fatalf("expected ease >= 2.5 for quality=4, got %f", ef)
	}
	if interval <= 0 {
		t.Fatalf("expected interval > 0, got %d", interval)
	}
	if reps != 2 {
		t.Fatalf("expected reps=2, got %d", reps)
	}
}

func TestSM2QualityClamping(t *testing.T) {
	// quality=6 should be clamped to 5
	ef5, _, _ := SM2Schedule(5, 2.5, 1, 1)
	ef6, _, _ := SM2Schedule(6, 2.5, 1, 1)
	if ef5 != ef6 {
		t.Fatalf("expected quality=6 clamped to 5: ef5=%f, ef6=%f", ef5, ef6)
	}

	// quality=-1 should be clamped to 0
	ef0, _, _ := SM2Schedule(0, 2.5, 1, 1)
	efNeg, _, _ := SM2Schedule(-1, 2.5, 1, 1)
	if ef0 != efNeg {
		t.Fatalf("expected quality=-1 clamped to 0: ef0=%f, efNeg=%f", ef0, efNeg)
	}
}

func TestSM2FirstReview(t *testing.T) {
	// First review of a card (reps=0, interval=0)
	// quality=3 (remembered with difficulty)
	ef, interval, reps := SM2Schedule(3, 2.5, 0, 0)
	if reps != 1 {
		t.Fatalf("expected reps=1, got %d", reps)
	}
	if interval != 1 {
		t.Fatalf("expected interval=1, got %d", interval)
	}
	if ef >= 2.6 {
		t.Fatalf("expected ease < 2.6 for quality=3, got %f", ef)
	}
}
