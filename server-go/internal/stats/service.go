package stats

import (
	"time"
)

// CumulativeReader provides O(1) all-time counters maintained on the
// subscription row. When nil (e.g. in tests), GetTotalStats falls back to a
// SUM over learning_stats.
type CumulativeReader interface {
	GetCumulativeTotals(userID int64) (msgs, convs, vocab int64, err error)
}

type Service struct {
	repo   *Repository
	cumRead CumulativeReader
}

func NewService(repo *Repository, cumRead CumulativeReader) *Service {
	return &Service{repo: repo, cumRead: cumRead}
}

func (s *Service) RecordConversation(userID int64) error {
	today := time.Now().Truncate(24 * time.Hour)
	return s.repo.UpsertDailyStats(userID, today, "conversation_count", 1)
}

func (s *Service) RecordMessage(userID int64) error {
	today := time.Now().Truncate(24 * time.Hour)
	return s.repo.UpsertDailyStats(userID, today, "message_count", 1)
}

func (s *Service) RecordVocabulary(userID int64) error {
	today := time.Now().Truncate(24 * time.Hour)
	return s.repo.UpsertDailyStats(userID, today, "vocabulary_count", 1)
}

// BatchRecordDailyStats increments multiple daily counters in a single DB
// round-trip. Use this instead of separate RecordMessage / RecordVocabulary
// calls when both counters need to be bumped for the same user+date (e.g. a
// chat message that also produced a vocabulary correction).
func (s *Service) BatchRecordDailyStats(userID int64, increments []FieldIncrement) error {
	today := time.Now().Truncate(24 * time.Hour)
	return s.repo.BatchUpsertDailyStats(userID, today, increments)
}

func (s *Service) GetSummary(userID int64) (*StatsSummary, error) {
	// These three lookups are independent — today's row, the streak run, and
	// the cumulative counters live in different tables/queries — so fire them
	// in parallel and wait for all three. Sequential execution would pay the
	// sum of their latencies; parallel execution pays only the slowest.
	type todayResult struct {
		stats *LearningStats
		err   error
	}
	todayCh := make(chan todayResult, 1)
	go func() {
		st, err := s.repo.GetTodayStats(userID)
		todayCh <- todayResult{stats: st, err: err}
	}()

	type streakResult struct {
		streak int
		err    error
	}
	streakCh := make(chan streakResult, 1)
	go func() {
		st, err := s.repo.GetStreak(userID)
		streakCh <- streakResult{streak: st, err: err}
	}()

	var totalConvs, totalMsgs, totalVocab int64
	var cumErr error
	if s.cumRead != nil {
		// O(1) read off the subscription row — maintained incrementally so we
		// don't SUM(...) over the entire learning_stats history on every call.
		totalMsgs, totalConvs, totalVocab, cumErr = s.cumRead.GetCumulativeTotals(userID)
	}

	var today *LearningStats
	var streak int
	for i := 0; i < 2; i++ {
		select {
		case tr := <-todayCh:
			if tr.err != nil {
				return nil, tr.err
			}
			today = tr.stats
		case sr := <-streakCh:
			if sr.err != nil {
				return nil, sr.err
			}
			streak = sr.streak
		}
	}
	if cumErr != nil {
		return nil, cumErr
	} else if s.cumRead == nil {
		totalConvs, totalMsgs, totalVocab, cumErr = s.repo.GetTotalStats(userID)
		if cumErr != nil {
			return nil, cumErr
		}
	}

	return &StatsSummary{
		Today: StatsDetail{
			Conversations: today.ConversationCount,
			Messages:      today.MessageCount,
			Vocabulary:    today.VocabularyCount,
			Streak:        streak,
		},
		Total: StatsDetail{
			Conversations: int(totalConvs),
			Messages:      int(totalMsgs),
			Vocabulary:    int(totalVocab),
			Streak:        streak,
		},
	}, nil
}

func (s *Service) GetDailyStats(userID int64, days int) ([]LearningStats, error) {
	endDate := time.Now().Truncate(24 * time.Hour)
	startDate := endDate.AddDate(0, 0, -days+1)
	return s.repo.GetStatsByUser(userID, startDate, endDate)
}

func (s *Service) GetTotalMessageCount(userID int64) (int64, error) {
	if s.cumRead != nil {
		msgs, _, _, err := s.cumRead.GetCumulativeTotals(userID)
		return msgs, err
	}
	_, totalMsgs, _, err := s.repo.GetTotalStats(userID)
	return totalMsgs, err
}