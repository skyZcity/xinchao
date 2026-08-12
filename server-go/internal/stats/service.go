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

func (s *Service) GetSummary(userID int64) (*StatsSummary, error) {
	todayStats, err := s.repo.GetTodayStats(userID)
	if err != nil {
		return nil, err
	}

	streak, err := s.repo.GetStreak(userID)
	if err != nil {
		return nil, err
	}

	var totalConvs, totalMsgs, totalVocab int64
	if s.cumRead != nil {
		// O(1) read off the subscription row — maintained incrementally so we
		// don't SUM(...) over the entire learning_stats history on every call.
		totalMsgs, totalConvs, totalVocab, err = s.cumRead.GetCumulativeTotals(userID)
		if err != nil {
			return nil, err
		}
	} else {
		totalConvs, totalMsgs, totalVocab, err = s.repo.GetTotalStats(userID)
		if err != nil {
			return nil, err
		}
	}

	return &StatsSummary{
		Today: StatsDetail{
			Conversations: todayStats.ConversationCount,
			Messages:      todayStats.MessageCount,
			Vocabulary:    todayStats.VocabularyCount,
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