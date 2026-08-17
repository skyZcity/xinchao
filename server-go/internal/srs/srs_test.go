package srs

import "testing"

func TestSM2PerfectRecallAdvancesInterval(t *testing.T) {
	// After first perfect recall: interval 1, repetitions 1
	r1 := SM2Schedule(5, 2.5, 0, 0)
	if r1.Repetitions != 1 {
		t.Fatalf("expected reps=1, got %d", r1.Repetitions)
	}
	if r1.EaseFactor <= 2.5 {
		t.Fatalf("expected ease > 2.5, got %f", r1.EaseFactor)
	}
	if r1.Interval != 1 {
		t.Fatalf("expected interval=1, got %d", r1.Interval)
	}

	// After second perfect recall: interval 6
	r2 := SM2Schedule(5, r1.EaseFactor, r1.Interval, r1.Repetitions)
	if r2.Repetitions != 2 {
		t.Fatalf("expected reps=2, got %d", r2.Repetitions)
	}
	if r2.Interval != 6 {
		t.Fatalf("expected interval=6, got %d", r2.Interval)
	}
	if r2.EaseFactor <= 2.5 {
		t.Fatalf("expected ease > 2.5, got %f", r2.EaseFactor)
	}

	// After third perfect recall: interval > 6
	r3 := SM2Schedule(5, r2.EaseFactor, r2.Interval, r2.Repetitions)
	if r3.Repetitions != 3 {
		t.Fatalf("expected reps=3, got %d", r3.Repetitions)
	}
	if r3.Interval <= 6 {
		t.Fatalf("expected interval > 6, got %d", r3.Interval)
	}
	if r3.EaseFactor <= 2.5 {
		t.Fatalf("expected ease > 2.5, got %f", r3.EaseFactor)
	}
}

func TestSM2ForgottenResetsInterval(t *testing.T) {
	// Card was well known (reps=5, interval=30, ease=2.5)
	// User completely forgot (quality=0)
	r := SM2Schedule(0, 2.5, 30, 5)
	if r.Interval != 1 {
		t.Fatalf("expected interval reset to 1, got %d", r.Interval)
	}
	if r.Repetitions != 0 {
		t.Fatalf("expected reps reset to 0, got %d", r.Repetitions)
	}
	if r.EaseFactor >= 2.5 {
		t.Fatalf("expected ease < 2.5 after forgetting, got %f", r.EaseFactor)
	}
}

func TestSM2EaseFloor(t *testing.T) {
	// Ease factor should never drop below 1.3
	r := SM2Schedule(0, 1.35, 1, 0)
	if r.EaseFactor != 1.3 {
		t.Fatalf("expected ease floor 1.3, got %f", r.EaseFactor)
	}
}

func TestSM2DecentRecallMaintainsEase(t *testing.T) {
	// quality=4 is "remembered with hesitation" — ease stays near 2.5
	r := SM2Schedule(4, 2.5, 6, 1)
	if r.EaseFactor < 2.5 {
		t.Fatalf("expected ease >= 2.5 for quality=4, got %f", r.EaseFactor)
	}
	if r.Interval <= 0 {
		t.Fatalf("expected interval > 0, got %d", r.Interval)
	}
	if r.Repetitions != 2 {
		t.Fatalf("expected reps=2, got %d", r.Repetitions)
	}
}

func TestSM2QualityClamping(t *testing.T) {
	// quality=6 should be clamped to 5
	r5 := SM2Schedule(5, 2.5, 1, 1)
	r6 := SM2Schedule(6, 2.5, 1, 1)
	if r5.EaseFactor != r6.EaseFactor {
		t.Fatalf("expected quality=6 clamped to 5: ef5=%f, ef6=%f", r5.EaseFactor, r6.EaseFactor)
	}

	// quality=-1 should be clamped to 0
	r0 := SM2Schedule(0, 2.5, 1, 1)
	rNeg := SM2Schedule(-1, 2.5, 1, 1)
	if r0.EaseFactor != rNeg.EaseFactor {
		t.Fatalf("expected quality=-1 clamped to 0: ef0=%f, efNeg=%f", r0.EaseFactor, rNeg.EaseFactor)
	}
}

func TestSM2FirstReview(t *testing.T) {
	// First review of a card (reps=0, interval=0)
	// quality=3 (remembered with difficulty)
	r := SM2Schedule(3, 2.5, 0, 0)
	if r.Repetitions != 1 {
		t.Fatalf("expected reps=1, got %d", r.Repetitions)
	}
	if r.Interval != 1 {
		t.Fatalf("expected interval=1, got %d", r.Interval)
	}
	if r.EaseFactor >= 2.6 {
		t.Fatalf("expected ease < 2.6 for quality=3, got %f", r.EaseFactor)
	}
}
