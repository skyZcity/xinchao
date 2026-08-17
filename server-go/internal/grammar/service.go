package grammar

import (
	"fmt"
	"time"

	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/internal/membership"
)

// Service handles grammar SRS business logic.
type Service struct {
	repo          *Repository
	gamificationSvc *gamification.Service
	membershipSvc *membership.Service
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// SetGamificationService attaches the gamification service so grammar SRS
// reviews fire the "review_grammar" daily task.
func (s *Service) SetGamificationService(g *gamification.Service) {
	s.gamificationSvc = g
}

// SetMembershipService attaches the membership service for cumulative
// counter maintenance (currently unused but kept for symmetry with flashcard).
func (s *Service) SetMembershipService(m *membership.Service) {
	s.membershipSvc = m
}

// GrammarReviewInfo enriches a GrammarReview with the underlying grammar
// point's title and level for the due-cards API response.
type GrammarReviewInfo struct {
	GrammarID   string `json:"grammar_id"`
	Title       string `json:"title"`
	Language    string `json:"language"`
	Level       string `json:"level"`
	JLPTLevel   string `json:"jlpt_level,omitempty"`
	Topic       string `json:"topic"`
	Pattern     string `json:"pattern,omitempty"`
	Explanation string `json:"explanation,omitempty"`
	EaseFactor  float64 `json:"ease_factor"`
	Interval    int     `json:"interval"`
	Repetitions int     `json:"repetitions"`
	NextReview  string  `json:"next_review"`
	LastReview  string  `json:"last_review"`
}

// DueCount returns the number of grammar points due for review for a user.
func (s *Service) DueCount(userID int64) (int, error) {
	reviews, err := s.repo.GetDue(userID, 1, time.Now())
	if err != nil {
		return 0, err
	}
	// Requested limit=1 but the query may return up to 1; we only know if
	// there's at least one due. For an exact count we'd need COUNT(*); this
	// is a best-effort approximation used for the due-banner.
	// Re-query with a larger limit to get the real count up to 100.
	all, err := s.repo.GetDue(userID, 100, time.Now())
	if err != nil {
		return len(reviews), nil
	}
	return len(all), nil
}

// GetDuePoints returns grammar points due for review, enriched with the
// static grammar-point metadata (title, level, etc.).
func (s *Service) GetDuePoints(userID int64, limit int) ([]GrammarReviewInfo, error) {
	reviews, err := s.repo.GetDue(userID, limit, time.Now())
	if err != nil {
		return nil, err
	}
	out := make([]GrammarReviewInfo, 0, len(reviews))
	for _, r := range reviews {
		point := Get(r.LanguageFromGrammarID(), r.GrammarID)
		if point == nil {
			continue
		}
		info := GrammarReviewInfo{
			GrammarID:   r.GrammarID,
			Title:       point.Title,
			Language:    point.Language,
			Level:       point.Level,
			JLPTLevel:   point.JLPTLevel,
			Topic:       point.Topic,
			Pattern:     point.Pattern,
			Explanation: point.Explanation,
			EaseFactor:  r.EaseFactor,
			Interval:    r.Interval,
			Repetitions: r.Repetitions,
			NextReview:  r.NextReview.Format("2006-01-02"),
		}
		if !r.LastReview.IsZero() {
			info.LastReview = r.LastReview.Format("2006-01-02")
		}
		out = append(out, info)
	}
	return out, nil
}

// LanguageFromGrammarID extracts the language code from a grammar_id like
// "vi-classifier" → "vi". Grammar IDs are prefixed with the language code.
func (r GrammarReview) LanguageFromGrammarID() string {
	if len(r.GrammarID) < 2 {
		return ""
	}
	// IDs are formatted as "{lang}-{slug}", e.g. "vi-classifier", "ja-particles".
	return r.GrammarID[:2]
}

// SubmitReview records a grammar-point review (quality 0-5) and updates its
// SM-2 SRS state. Returns the updated review state.
func (s *Service) SubmitReview(userID int64, grammarID string, quality int) (*GrammarReview, error) {
	if quality < 0 || quality > 5 {
		return nil, fmt.Errorf("quality must be 0-5, got %d", quality)
	}

	now := time.Now()
	if err := s.repo.SubmitReview(userID, grammarID, quality, now); err != nil {
		return nil, fmt.Errorf("submit grammar review: %w", err)
	}

	// Re-read the updated row so we can return the new state to the caller.
	review, _ := s.repo.GetReview(userID, grammarID)

	// Fire gamification event: bump the daily "review_grammar" task.
	// Best-effort — a gamification failure must never fail the review itself.
	if s.gamificationSvc != nil {
		_, _, _, _ = s.gamificationSvc.RecordAction(userID, "review_grammar")
	}

	return review, nil
}

// IsInReview reports whether the user has added the grammar point to their
// SRS review queue (i.e. has a grammar_reviews row for it).
func (s *Service) IsInReview(userID int64, grammarID string) (bool, error) {
	return s.repo.HasReview(userID, grammarID)
}

// CountReviewedByLang returns the number of distinct grammar points the user
// has reviewed in the given language. Satisfies learn.GrammarProgressReader.
func (s *Service) CountReviewedByLang(userID int64, lang string) (int64, error) {
	return s.repo.CountReviewedByLang(userID, lang)
}

// GrammarDueCount returns the number of grammar points due for review for a
// user across all languages. Used by the learn-path today-todo aggregator.
func (s *Service) GrammarDueCount(userID int64) (int64, error) {
	return s.repo.DueCount(userID)
}
