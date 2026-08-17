package flashcard

import (
	"fmt"
	"log"
	"time"

	"github.com/xinchao/server-go/internal/membership"
)

// EventCallback is called after flashcard actions for gamification integration.
type EventCallback func(userID int64, action string)

// Service handles flashcard business logic.
type Service struct {
	repo          *Repository
	eventCallback EventCallback
	// Optional membership service for maintaining the cumulative counters
	// (total_cards_reviewed, total_decks_completed) used by gamification
	// achievement badges.
	membershipSvc *membership.Service
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// SetEventCallback sets an optional callback for gamification events.
func (s *Service) SetEventCallback(cb EventCallback) {
	s.eventCallback = cb
}

// SetMembershipService attaches the membership service so flashcard reviews
// maintain the cumulative counters that achievement badges (百词斩 / 五百词 /
// 三套卡组) depend on.
func (s *Service) SetMembershipService(m *membership.Service) {
	s.membershipSvc = m
}

// GetDueCards returns cards due for review for a user in a deck.
func (s *Service) GetDueCards(userID, deckID int64, limit int) ([]ReviewCard, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	// Ensure review entries exist for all cards
	_, err := s.repo.EnsureReviewsForDeck(userID, deckID)
	if err != nil {
		return nil, fmt.Errorf("ensure reviews: %w", err)
	}
	return s.repo.GetDueCards(userID, deckID, limit)
}

// SubmitReview records a review quality and updates SRS state.
// quality: 0-5 (SM-2 scale).
func (s *Service) SubmitReview(userID, cardID, deckID int64, quality int) (*Review, error) {
	if quality < 0 || quality > 5 {
		return nil, fmt.Errorf("quality must be 0-5, got %d", quality)
	}

	now := time.Now()

	// Single round-trip: the repository reads the current SRS state, applies
	// the SM-2 scheduling formula, and upserts the updated row atomically.
	// Previously this was GetReview (SELECT) + UpsertReview (UPSERT) — two
	// round-trips with a read-modify-write race window.
	if err := s.repo.SubmitReview(userID, cardID, deckID, quality, now); err != nil {
		return nil, fmt.Errorf("submit review: %w", err)
	}

	// Re-read the updated row so we can return the new state to the caller.
	// This is a best-effort read; if it fails we still succeeded above.
	review, _ := s.repo.GetReview(userID, cardID)

	// Maintain the cumulative counters that achievement badges depend on
	// BEFORE firing the gamification event, so the async achievement
	// re-check inside RecordAction sees the fresh counter values.
	// Best-effort: a counter lag must never fail the review itself.
	if s.membershipSvc != nil {
		if err := s.membershipSvc.IncrementCumulative(userID, "total_cards_reviewed"); err != nil {
			log.Printf("flashcard increment cards_reviewed (userID=%d): %v", userID, err)
		}
		// Detect the moment a deck becomes fully reviewed (every card reviewed
		// at least once) and record the completion once for the deck_complete_3
		// badge. The check is only meaningful after the review above landed.
		complete, err := s.repo.DeckCompleteCheck(userID, deckID)
		if err != nil {
			log.Printf("flashcard deck complete check (userID=%d, deck=%d): %v", userID, deckID, err)
		} else if complete {
			if err := s.membershipSvc.CompleteDeck(userID, deckID); err != nil {
				log.Printf("flashcard complete deck (userID=%d, deck=%d): %v", userID, deckID, err)
			}
		}
	}

	// Fire gamification event (daily task progress + points + async achievement
	// re-check, which now sees the updated counters above).
	if s.eventCallback != nil {
		s.eventCallback(userID, "review_card")
	}

	return review, nil
}

// GetDeckStats returns statistics for a user's deck.
func (s *Service) GetDeckStats(userID, deckID int64) (*DeckStats, error) {
	return s.repo.GetDeckStats(userID, deckID)
}

// AddFromVocabulary imports vocabulary words into a flashcard deck.
func (s *Service) AddFromVocabulary(userID, deckID int64, vocab []VocabImport) (int, error) {
	if len(vocab) == 0 {
		return 0, nil
	}
	// Batch the card INSERT into a single multi-row query instead of one
	// round-trip per card. ON CONFLICT (deck_id, front_text) DO NOTHING makes
	// this idempotent, so re-imports are safe.
	cards := make([]*Card, 0, len(vocab))
	for i, v := range vocab {
		cards = append(cards, &Card{
			DeckID:             deckID,
			FrontText:          v.FrontText,
			BackText:           v.BackText,
			Pronunciation:      v.Pronunciation,
			SortOrder:          i + 1,
		})
	}
	if err := s.repo.BatchSeedCards(cards); err != nil {
		return 0, fmt.Errorf("batch seed cards: %w", err)
	}

	// Ensure review entries for all newly added cards
	if _, err := s.repo.EnsureReviewsForDeck(userID, deckID); err != nil {
		return 0, fmt.Errorf("ensure reviews: %w", err)
	}

	return len(vocab), nil
}

// VocabImport is a simplified vocabulary entry for flashcard import.
type VocabImport struct {
	FrontText     string `json:"front_text"`
	BackText      string `json:"back_text"`
	Pronunciation string `json:"pronunciation"`
}

// ResetUserProgress deletes all review records for a user.
func (s *Service) ResetUserProgress(userID int64) error {
	return s.repo.ResetUserProgress(userID)
}

// SeedPrebuiltDecks inserts all pre-built decks and their cards.
// Returns the number of decks seeded (skips existing ones).
func (s *Service) SeedPrebuiltDecks() (int, error) {
	prebuilt := GetPrebuiltDecks()
	seeded := 0
	for _, pd := range prebuilt {
		deck := &Deck{
			Title:      pd.Title,
			Language:   pd.Language,
			Description: pd.Description,
			IsPrebuilt: true,
			SortOrder:  pd.SortOrder,
		}
		saved, err := s.repo.SeedDeck(deck)
		if err != nil {
			return seeded, fmt.Errorf("seed deck %q: %w", pd.Title, err)
		}
		for i, pc := range pd.Cards {
			card := &Card{
				DeckID:             saved.ID,
				FrontText:          pc.FrontText,
				BackText:           pc.BackText,
				Pronunciation:      pc.Pronunciation,
				IPA:                pc.IPA,
				Furigana:           pc.Furigana,
				Pinyin:             pc.Pinyin,
				ExampleSentence:    pc.ExampleSentence,
				ExampleTranslation: pc.ExampleTranslation,
				SortOrder:          i + 1,
			}
			if err := s.repo.SeedCard(card); err != nil {
				return seeded, fmt.Errorf("seed card %q: %w", pc.FrontText, err)
			}
		}
		seeded++
	}
	return seeded, nil
}
