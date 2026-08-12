package gamification

import "time"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetDailyTasks(userID int64) ([]DailyTask, error) {
	return s.repo.GetOrCreateDailyTasks(userID, time.Now())
}

func (s *Service) RecordAction(userID int64, action string) (int, int, []DailyTask, error) {
	taskType := actionToTaskType(action)
	if taskType == "" {
		return 0, 0, nil, nil
	}

	if err := s.repo.UpdateTaskProgress(userID, taskType, 1); err != nil {
		return 0, 0, nil, err
	}

	completed, err := s.repo.CheckAndCompleteTasks(userID)
	if err != nil {
		return 0, 0, nil, err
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
		if err := s.repo.AwardAchievement(userID, check.badgeType, check.name, check.desc); err != nil {
			continue
		}
		newBadges = append(newBadges, Achievement{
			UserID:      userID,
			BadgeType:   check.badgeType,
			BadgeName:   check.name,
			Description: check.desc,
		})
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
	case "learn_alphabet":
		return "learn_alphabet"
	default:
		return ""
	}
}
