package gamification

import (
	"time"

	"github.com/xinchao/server-go/internal/membership"
)

type Service struct {
	repo *Repository
	// Optional dependencies used by RefreshAchievements to assemble a full
	// AchievementStats snapshot and re-evaluate badge conditions after every
	// action. Nil-safe so tests and the flashcard event-callback path (which
	// only needs task progress + points) keep working without them wired up.
	membershipSvc *membership.Service
	streakReader  StreakReader
}

// StreakReader is the subset of the stats repository needed to compute the
// consecutive-day streak used by streak-based badges. stats.Repository
// satisfies this interface.
type StreakReader interface {
	GetStreak(userID int64) (int, error)
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// SetMembershipService attaches the membership service so RefreshAchievements
// can read the cumulative counters (messages, cards, grammar points, decks,
// alphabet flags) maintained on the subscription row.
func (s *Service) SetMembershipService(svc *membership.Service) {
	s.membershipSvc = svc
}

// SetStreakReader attaches a streak reader (e.g. *stats.Repository) so
// RefreshAchievements can evaluate the streak-based badges.
func (s *Service) SetStreakReader(r StreakReader) {
	s.streakReader = r
}

func (s *Service) GetDailyTasks(userID int64) ([]DailyTask, error) {
	return s.repo.GetOrCreateDailyTasks(userID, time.Now())
}

func (s *Service) RecordAction(userID int64, action string) (int, int, []DailyTask, error) {
	taskType := actionToTaskType(action)
	if taskType == "" {
		return 0, 0, nil, nil
	}

	points, level, completed, err := s.recordActionInner(userID, action)
	if err != nil {
		return 0, 0, nil, err
	}

	// Re-evaluate badge conditions in the background: the action may have
	// pushed a cumulative counter (messages, cards, grammar points, etc.) or
	// the level over a badge threshold. Running this async keeps the hot path
	// (chat send, flashcard review) snappy; ON CONFLICT DO NOTHING in
	// BatchAwardAchievements makes concurrent duplicate awards safe.
	if s.membershipSvc != nil || s.streakReader != nil {
		go func() {
			if _, err := s.RefreshAchievements(userID); err != nil {
				// Best-effort: a missed badge check must never fail the
				// user's primary action (sending a message, reviewing a card).
			}
		}()
	}

	return points, level, completed, nil
}

// recordActionInner is the synchronous core of RecordAction: task progress,
// points, level, and completed-task detection.
func (s *Service) recordActionInner(userID int64, action string) (int, int, []DailyTask, error) {
	taskType := actionToTaskType(action)
	if taskType == "" {
		return 0, 0, nil, nil
	}

	// Atomically increment the task progress and, if the new progress reaches
	// the target, mark it completed — all in one DB round-trip. This replaces
	// the previous UpdateTaskProgress (1 RT) + CheckAndCompleteTasks (1 RT)
	// pair, cutting the per-action gamification overhead in half.
	completedTask, err := s.repo.IncrementAndCheckTask(userID, taskType, 1)
	if err != nil {
		return 0, 0, nil, err
	}

	var completed []DailyTask
	if completedTask != nil {
		// The task we just bumped crossed its threshold — already marked done
		// by IncrementAndCheckTask.
		completed = []DailyTask{*completedTask}
	} else {
		// Progress increased but didn't complete this task. Other tasks for
		// this user could still be completable if an external process updated
		// their progress (rare — normally every increment flows through here).
		completed, err = s.repo.CheckAndCompleteTasks(userID)
		if err != nil {
			return 0, 0, nil, err
		}
	}

	totalPoints := 0
	for _, task := range completed {
		totalPoints += task.Reward
	}

	points, level := 0, 0
	if totalPoints > 0 {
		points, level, err = s.repo.AddPoints(userID, totalPoints)
		if err != nil {
			return 0, 0, nil, err
		}
	}

	return points, level, completed, nil
}

// RefreshAchievements assembles the user's current AchievementStats from the
// cumulative counters on the subscription row, the learning-streak, and the
// current level, then evaluates every badge condition and awards any newly
// earned badges. Call this after actions that advance a counter or level
// (send a message, review a card, learn a grammar point) so badges like
// 百句突破 / 百词斩 / 语法入门 actually trigger.
func (s *Service) RefreshAchievements(userID int64) ([]Achievement, error) {
	var stats AchievementStats

	if s.membershipSvc != nil {
		cum, err := s.membershipSvc.GetAllCumulativeStats(userID)
		if err != nil {
			// Degraded: skip achievement checks rather than fail the caller.
			return nil, nil
		}
		stats.TotalConversations = int(cum.TotalConversations)
		stats.TotalMessages = int(cum.TotalMessages)
		stats.TotalVocabulary = int(cum.TotalVocabulary)
		stats.TotalCardsReviewed = int(cum.TotalCardsReviewed)
		stats.GrammarPointsLearned = int(cum.TotalGrammarPoints)
		stats.DecksCompleted = int(cum.TotalDecksCompleted)
		stats.AlphabetCompletedVI = cum.AlphabetCompletedVI
		stats.AlphabetCompletedJA = cum.AlphabetCompletedJA
	}

	if s.streakReader != nil {
		streak, err := s.streakReader.GetStreak(userID)
		if err == nil {
			stats.Streak = streak
		}
	}

	if s.repo != nil {
		if up, err := s.repo.GetUserPoints(userID); err == nil && up != nil {
			stats.Level = up.Level
		}
	}

	return s.CheckAchievements(userID, stats)
}

func (s *Service) GetAchievements(userID int64) ([]Achievement, error) {
	return s.repo.GetAchievements(userID)
}

func (s *Service) CheckAchievements(userID int64, stats AchievementStats) ([]Achievement, error) {
	var newBadges []Achievement

	// Fetch all already-earned badge types in a single query instead of one
	// HasAchievement query per candidate badge (up to 17 round-trips).
	have, err := s.repo.ListBadgeTypes(userID)
	if err != nil {
		return nil, err
	}

	checks := []struct {
		badgeType string
		name      string
		desc      string
		condition bool
	}{
		{"first_conversation", "初次对话", "完成第一次 AI 对话", stats.TotalConversations >= 1},
		{"vocabulary_collector", "词汇收集者", "收藏 10 个生词", stats.TotalVocabulary >= 10},
		{"streak_3", "三天打鱼", "连续学习 3 天", stats.Streak >= 3},
		{"streak_7", "一周坚持", "连续学习 7 天", stats.Streak >= 7},
		{"streak_30", "月度达人", "连续学习 30 天", stats.Streak >= 30},
		{"message_100", "百句突破", "累计发送 100 条消息", stats.TotalMessages >= 100},
		{"message_500", "五百句", "累计发送 500 条消息", stats.TotalMessages >= 500},
		{"level_5", "进阶学习者", "达到 5 级", stats.Level >= 5},
		{"level_10", "高级学习者", "达到 10 级", stats.Level >= 10},
		// Beginner learning
		{"alphabet_master_vi", "越南语字母大师", "完成越南语全部字母学习", stats.AlphabetCompletedVI},
		{"alphabet_master_ja", "五十音达人", "完成平假名和片假名学习", stats.AlphabetCompletedJA},
		{"grammar_10", "语法入门", "学习 10 个语法点", stats.GrammarPointsLearned >= 10},
		{"grammar_30", "语法进阶", "学习 30 个语法点", stats.GrammarPointsLearned >= 30},
		{"card_100", "百词斩", "累计复习 100 张单词卡", stats.TotalCardsReviewed >= 100},
		{"card_500", "五百词", "累计复习 500 张单词卡", stats.TotalCardsReviewed >= 500},
		{"deck_complete_3", "三套卡组", "完成 3 套单词卡学习", stats.DecksCompleted >= 3},
		{"srs_streak_7", "记忆达人", "连续 7 天使用单词卡复习", stats.Streak >= 7},
	}

	for _, check := range checks {
		if !check.condition {
			continue
		}
		if _, exists := have[check.badgeType]; exists {
			continue
		}
		newBadges = append(newBadges, Achievement{
			UserID:      userID,
			BadgeType:   check.badgeType,
			BadgeName:   check.name,
			Description: check.desc,
		})
	}

	// Single batch insert for all newly earned badges instead of one INSERT
	// round-trip per badge. ON CONFLICT DO NOTHING (in the repository) makes
	// this safe against concurrent duplicate awards.
	if len(newBadges) > 0 {
		if err := s.repo.BatchAwardAchievements(newBadges); err != nil {
			return nil, err
		}
	}

	return newBadges, nil
}

func (s *Service) GetUserPoints(userID int64) (*UserPoints, error) {
	return s.repo.GetUserPoints(userID)
}

type AchievementStats struct {
	TotalConversations int
	TotalMessages      int
	TotalVocabulary    int
	Streak             int
	Level              int
	// Beginner learning
	TotalCardsReviewed   int
	GrammarPointsLearned int
	DecksCompleted       int
	AlphabetCompletedVI  bool
	AlphabetCompletedJA  bool
}

func actionToTaskType(action string) string {
	switch action {
	case "send_message":
		return "send_messages"
	case "save_vocabulary":
		return "learn_vocabulary"
	case "create_conversation":
		return "start_conversation"
	case "play_audio":
		return "play_audio"
	case "review_card":
		return "review_cards"
	case "learn_grammar":
		return "learn_grammar"
	case "review_grammar":
		return "review_grammar"
	case "learn_alphabet":
		return "learn_alphabet"
	default:
		return ""
	}
}
