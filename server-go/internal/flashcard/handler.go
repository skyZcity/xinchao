package flashcard

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	svc *Service
	repo *Repository
}

func NewHandler(svc *Service, repo *Repository) *Handler {
	return &Handler{svc: svc, repo: repo}
}

// ListDecks returns all available decks (pre-built + user-created).
// GET /api/flashcard/decks?language=vi
func (h *Handler) ListDecks(c *gin.Context) {
	userID := c.GetInt64("userID")
	language := c.Query("language")

	decks, err := h.repo.ListDecksByUser(userID, language)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list decks failed")
		return
	}

	if decks == nil {
		decks = []Deck{}
	}

	// Attach stats for all decks in two batched queries instead of 2N
	// round-trips (one GetDeckStats call per deck).
	deckIDs := make([]int64, 0, len(decks))
	for _, d := range decks {
		deckIDs = append(deckIDs, d.ID)
	}
	batch, err := h.repo.BatchDeckStats(userID, deckIDs)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list decks failed")
		return
	}

	type DeckWithStats struct {
		Deck
		TotalCards  int `json:"total_cards"`
		LearnedCards int `json:"learned_cards"`
		DueCards    int `json:"due_cards"`
	}

	result := make([]DeckWithStats, len(decks))
	for i, d := range decks {
		s := batch[d.ID]
		result[i] = DeckWithStats{
			Deck:         d,
			TotalCards:   s.TotalCards,
			LearnedCards: s.LearnedCards,
			DueCards:     s.DueCards,
		}
	}

	response.Success(c, result)
}

// ListCards returns cards in a deck, paginated.
// GET /api/flashcard/decks/:id/cards?limit=50&offset=0
func (h *Handler) ListCards(c *gin.Context) {
	deckID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid deck id")
		return
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 200 {
			limit = parsed
		}
	}
	offset := 0
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	cards, err := h.repo.ListCardsByDeck(deckID, limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list cards failed")
		return
	}
	if cards == nil {
		cards = []Card{}
	}
	response.Success(c, cards)
}

// GetDueCards returns cards due for review.
// GET /api/flashcard/review?deck_id=X&limit=20
func (h *Handler) GetDueCards(c *gin.Context) {
	userID := c.GetInt64("userID")

	deckID, err := strconv.ParseInt(c.Query("deck_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid deck_id")
		return
	}

	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	cards, err := h.svc.GetDueCards(userID, deckID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get due cards failed")
		return
	}
	if cards == nil {
		cards = []ReviewCard{}
	}
	response.Success(c, cards)
}

// SubmitReview records a review quality for a card.
// POST /api/flashcard/review
// Body: {"card_id": 1, "deck_id": 1, "quality": 5}
func (h *Handler) SubmitReview(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req struct {
		CardID  int64 `json:"card_id" binding:"required"`
		DeckID  int64 `json:"deck_id" binding:"required"`
		Quality int   `json:"quality" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: card_id, deck_id, quality required")
		return
	}

	review, err := h.svc.SubmitReview(userID, req.CardID, req.DeckID, req.Quality)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, review)
}

// GetDeckStats returns review statistics for a deck.
// GET /api/flashcard/decks/:id/stats
func (h *Handler) GetDeckStats(c *gin.Context) {
	userID := c.GetInt64("userID")

	deckID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid deck id")
		return
	}

	stats, err := h.svc.GetDeckStats(userID, deckID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get stats failed")
		return
	}
	response.Success(c, stats)
}

// SeedPrebuiltDecks inserts all pre-built decks and cards.
// POST /api/flashcard/seed
func (h *Handler) SeedPrebuiltDecks(c *gin.Context) {
	seeded, err := h.svc.SeedPrebuiltDecks()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, gin.H{"seeded": seeded})
}

// ResetProgress deletes all review records for the current user.
// DELETE /api/flashcard/reset
func (h *Handler) ResetProgress(c *gin.Context) {
	userID := c.GetInt64("userID")
	if err := h.svc.ResetUserProgress(userID); err != nil {
		response.Error(c, http.StatusInternalServerError, "reset progress failed")
		return
	}
	response.Success(c, gin.H{"message": "学习进度已重置"})
}

// AddFromVocabulary imports vocabulary items into a deck.
// POST /api/flashcard/decks/:id/add-from-vocabulary
func (h *Handler) AddFromVocabulary(c *gin.Context) {
	userID := c.GetInt64("userID")

	deckID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid deck id")
		return
	}

	var req struct {
		Items []VocabImport `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: items required")
		return
	}

	added, err := h.svc.AddFromVocabulary(userID, deckID, req.Items)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(c, gin.H{"added": added})
}
