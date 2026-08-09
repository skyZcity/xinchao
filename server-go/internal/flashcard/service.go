package flashcard

import (
	"fmt"
	"time"
)

// EventCallback is called after flashcard actions for gamification integration.
type EventCallback func(userID int64, action string)

// Service handles flashcard business logic.
type Service struct {
	repo          *Repository
	eventCallback EventCallback
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// SetEventCallback sets an optional callback for gamification events.
func (s *Service) SetEventCallback(cb EventCallback) {
	s.eventCallback = cb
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

	// Get current review state
	review, err := s.repo.GetReview(userID, cardID)
	if err != nil {
		return nil, fmt.Errorf("get review: %w", err)
	}

	// Calculate new SRS values
	ef, interval, reps := SM2Schedule(quality, review.EaseFactor, review.Interval, review.Repetitions)

	now := time.Now()
	review.EaseFactor = ef
	review.Interval = interval
	review.Repetitions = reps
	review.NextReview = now.AddDate(0, 0, interval).Truncate(24 * time.Hour)
	review.LastReview = &now

	if err := s.repo.UpsertReview(review); err != nil {
		return nil, fmt.Errorf("save review: %w", err)
	}

	// Fire gamification event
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
	deck, err := s.repo.GetDeckByID(deckID)
	if err != nil {
		return 0, fmt.Errorf("get deck: %w", err)
	}

	added := 0
	for _, v := range vocab {
		card := &Card{
			DeckID:        deckID,
			FrontText:     v.FrontText,
			BackText:      v.BackText,
			Pronunciation: v.Pronunciation,
		}
		if err := s.repo.SeedCard(card); err != nil {
			return added, fmt.Errorf("seed card: %w", err)
		}
		_ = deck // language info available for future validation
		added++
	}

	// Ensure review entries for all newly added cards
	if _, err := s.repo.EnsureReviewsForDeck(userID, deckID); err != nil {
		return added, fmt.Errorf("ensure reviews: %w", err)
	}

	return added, nil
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
