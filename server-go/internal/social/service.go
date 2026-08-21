package social

import (
	"fmt"
	"sort"
	"time"

	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/internal/stats"
	"github.com/xinchao/server-go/internal/user"
)

// FreezeCost is the point cost to purchase one streak freeze.
const FreezeCost = 50

// Challenge types accepted when creating a weekly challenge. These map to
// columns in the daily_stats table.
var validChallengeTypes = map[string]func(ds *stats.LearningStats) int{
	"send_messages":       func(ds *stats.LearningStats) int { return ds.MessageCount },
	"learn_vocab":         func(ds *stats.LearningStats) int { return ds.VocabularyCount },
	"start_conversation":  func(ds *stats.LearningStats) int { return ds.ConversationCount },
}

// Service implements streak-freeze, weekly-challenge, friend, and leaderboard
// logic for the retention phase (Phase 10).
type Service struct {
	repo       *Repository
	gamificationRepo *gamification.Repository
	statsRepo  *stats.Repository
	userRepo   *user.Repository
}

func NewService(
	repo *Repository,
	gamificationRepo *gamification.Repository,
	statsRepo *stats.Repository,
	userRepo *user.Repository,
) *Service {
	return &Service{
		repo:             repo,
		gamificationRepo: gamificationRepo,
		statsRepo:        statsRepo,
		userRepo:         userRepo,
	}
}

// ── Streak Freeze ───────────────────────────────────────────────────────────

// BuyFreeze deducts FreezeCost points from the user and creates an unused
// freeze for today's date. Returns the updated (points, level) on success.
func (s *Service) BuyFreeze(userID int64) (int, int, error) {
	existing, err := s.repo.GetUnusedFreezeForDate(userID, time.Now())
	if err != nil {
		return 0, 0, err
	}
	if existing != nil {
		return 0, 0, fmt.Errorf("今天已有未使用的冻结卡")
	}

	points, level, err := s.gamificationRepo.AddPoints(userID, -FreezeCost)
	if err != nil {
		return 0, 0, fmt.Errorf("deduct points: %w", err)
	}

	f := &StreakFreeze{UserID: userID, FreezeDate: time.Now().Truncate(24 * time.Hour)}
	if err := s.repo.CreateFreeze(f); err != nil {
		// Rollback: refund the points.
		_, _, _ = s.gamificationRepo.AddPoints(userID, FreezeCost)
		return 0, 0, fmt.Errorf("create freeze: %w", err)
	}
	return points, level, nil
}

// GetStreak satisfies gamification.StreakReader — returns the effective streak
// (with freeze protection) so streak-based badges reflect freeze usage.
func (s *Service) GetStreak(userID int64) (int, error) {
	return s.GetEffectiveStreak(userID)
}

// GetEffectiveStreak returns the user's streak count, consuming unused freezes
// to bridge gap days encountered while counting backwards from today.
//
// The count always starts from today: if the user has no activity today there
// is no active streak to report (a freeze cannot create a streak out of thin
// air). Otherwise we count backwards from yesterday, bridging any gap days
// with unused freezes via countBackFrom.
func (s *Service) GetEffectiveStreak(userID int64) (int, error) {
	todayStats, err := s.statsRepo.GetTodayStats(userID)
	if err != nil {
		return 0, err
	}
	if !todayStats.HasActivity() {
		return 0, nil
	}

	yesterday := time.Now().AddDate(0, 0, -1).Truncate(24 * time.Hour)
	return 1 + s.countBackFrom(userID, yesterday), nil
}

// countBackFrom counts consecutive studied days backwards from the given date,
// consuming unused freezes for any gap dates encountered.
func (s *Service) countBackFrom(userID int64, from time.Time) int {
	dailyStats, err := s.statsRepo.GetStatsByUser(userID, from.AddDate(0, 0, -30), from)
	if err != nil {
		return 0
	}
	dateSet := map[string]bool{}
	for _, ds := range dailyStats {
		if ds.HasActivity() {
			dateSet[ds.StatDate.Format("2006-01-02")] = true
		}
	}
	count := 0
	cur := from
	for {
		if dateSet[cur.Format("2006-01-02")] {
			count++
			cur = cur.AddDate(0, 0, -1)
		} else {
			freeze, err := s.repo.GetUnusedFreezeForDate(userID, cur)
			if err != nil || freeze == nil {
				break
			}
			_ = s.repo.ConsumeFreeze(freeze.ID)
			count++
			cur = cur.AddDate(0, 0, -1)
		}
	}
	return count
}

// ── Weekly Challenges ───────────────────────────────────────────────────────

// StartOfWeek returns Monday 00:00 and Sunday 23:59:59 of the current week.
func StartOfWeek(now time.Time) (start, end time.Time) {
	d := now.Truncate(24 * time.Hour)
	weekday := int(d.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	start = d.AddDate(0, 0, -(weekday - 1))
	end = start.AddDate(0, 0, 7).Add(-time.Second)
	return start, end
}

// CreateChallenge sets or updates a weekly challenge for the user.
func (s *Service) CreateChallenge(userID int64, challengeType string, target, reward int) error {
	if _, ok := validChallengeTypes[challengeType]; !ok {
		return fmt.Errorf("不支持的挑战类型 %q", challengeType)
	}
	if target <= 0 || target > 1000 {
		return fmt.Errorf("目标值必须在 1-1000 之间")
	}
	if reward <= 0 || reward > 500 {
		return fmt.Errorf("奖励值必须在 1-500 之间")
	}
	weekStart, weekEnd := StartOfWeek(time.Now())
	c := &WeeklyChallenge{
		UserID:        userID,
		ChallengeType: challengeType,
		Target:        target,
		Reward:        reward,
		WeekStart:     weekStart,
		WeekEnd:       weekEnd,
	}
	return s.repo.UpsertChallenge(c)
}

// GetChallengeProgress computes the current progress for a challenge type over
// the challenge's week window.
func (s *Service) GetChallengeProgress(userID int64, challengeType string, weekStart time.Time) (int, error) {
	fieldFn, ok := validChallengeTypes[challengeType]
	if !ok {
		return 0, fmt.Errorf("不支持的挑战类型 %q", challengeType)
	}
	weekEnd := weekStart.AddDate(0, 0, 7)
	dailyStats, err := s.statsRepo.GetStatsByUser(userID, weekStart, weekEnd)
	if err != nil {
		return 0, err
	}
	var total int
	for i := range dailyStats {
		total += fieldFn(&dailyStats[i])
	}
	return total, nil
}

// SyncChallengeProgress refreshes the stored progress for a challenge from the
// underlying daily stats and recomputes completion. Returns the updated
// challenge, or nil if not found.
func (s *Service) SyncChallengeProgress(c *WeeklyChallenge) (*WeeklyChallenge, error) {
	progress, err := s.GetChallengeProgress(c.UserID, c.ChallengeType, c.WeekStart)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateChallengeProgress(c.ID, progress); err != nil {
		return nil, err
	}
	c.Progress = progress
	c.Completed = progress >= c.Target
	return c, nil
}

// ClaimChallenge verifies completion, awards the reward, and marks claimed.
// Returns (newPoints, newLevel) on success.
func (s *Service) ClaimChallenge(userID int64, challengeID int64) (int, int, error) {
	c, err := s.repo.GetChallenge(challengeID)
	if err != nil {
		return 0, 0, err
	}
	if c.UserID != userID {
		return 0, 0, fmt.Errorf("无权领取此挑战")
	}
	if c.Claimed {
		return 0, 0, fmt.Errorf("奖励已领取")
	}

	c, err = s.SyncChallengeProgress(c)
	if err != nil {
		return 0, 0, err
	}
	if c.Progress < c.Target {
		return 0, 0, fmt.Errorf("挑战未完成（进度 %d/%d）", c.Progress, c.Target)
	}

	points, level, err := s.gamificationRepo.AddPoints(userID, c.Reward)
	if err != nil {
		return 0, 0, fmt.Errorf("award points: %w", err)
	}
	if err := s.repo.ClaimChallenge(c.ID); err != nil {
		return 0, 0, err
	}
	return points, level, nil
}

// ── Friends ─────────────────────────────────────────────────────────────────

// SendFriendRequest creates a pending request from the current user to the
// target. Returns an error if they're already friends or a request exists.
func (s *Service) SendFriendRequest(requesterID, addresseeID int64) error {
	if requesterID == addresseeID {
		return fmt.Errorf("不能添加自己为好友")
	}
	if s.repo.HasFriendshipBetween(requesterID, addresseeID) {
		return fmt.Errorf("已是好友或已有待处理请求")
	}
	return s.repo.SendFriendRequest(requesterID, addresseeID)
}

// AcceptFriendRequest accepts a pending incoming request.
func (s *Service) AcceptFriendRequest(requesterID, addresseeID int64) error {
	return s.repo.AcceptFriendRequest(requesterID, addresseeID)
}

// DeclineFriendRequest deletes a pending incoming request.
func (s *Service) DeclineFriendRequest(requesterID, addresseeID int64) error {
	return s.repo.DeclineFriendRequest(requesterID, addresseeID)
}

// ── Leaderboard ─────────────────────────────────────────────────────────────

// GetLeaderboard returns the user's friends ranked by points (desc), with the
// current user's position inserted.
func (s *Service) GetLeaderboard(userID int64, limit int) ([]LeaderboardEntry, int, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	friendIDs, err := s.repo.GetMutualFriends(userID)
	if err != nil {
		return nil, 0, err
	}
	if len(friendIDs) == 0 {
		return nil, 0, nil
	}

	allIDs := append([]int64{userID}, friendIDs...)
	pointsList, err := s.gamificationRepo.GetUsersPoints(allIDs)
	if err != nil {
		return nil, 0, err
	}

	entries := make([]LeaderboardEntry, 0, len(pointsList))
	for _, p := range pointsList {
		streak, _ := s.statsRepo.GetStreak(p.UserID)
		u, _ := s.userRepo.GetByID(p.UserID)
		nick := ""
		un := ""
		if u != nil {
			nick = u.Nickname
			if u.Username != nil {
				un = *u.Username
			}
		}
		entries = append(entries, LeaderboardEntry{
			UserID:   p.UserID,
			Username: un,
			Nickname: nick,
			Points:   p.TotalPoints,
			Level:    p.Level,
			Streak:   streak,
			IsMe:     p.UserID == userID,
		})
	}

	// Sort by points desc, then level desc, then streak desc.
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Points != entries[j].Points {
			return entries[i].Points > entries[j].Points
		}
		if entries[i].Level != entries[j].Level {
			return entries[i].Level > entries[j].Level
		}
		return entries[i].Streak > entries[j].Streak
	})

	myRank := 0
	for i := range entries {
		entries[i].Rank = i + 1
		if entries[i].IsMe {
			myRank = entries[i].Rank
		}
	}
	return entries, myRank, nil
}
