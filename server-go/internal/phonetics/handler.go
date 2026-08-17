package phonetics

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/internal/membership"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	// Optional gamification integration — fires when a user browses an
	// alphabet/kana catalog (the "learn_alphabet" daily task and the
	// alphabet_master_* beginner badges).
	gamificationSvc *gamification.Service
	membershipSvc   *membership.Service
}

func NewHandler() *Handler {
	return &Handler{}
}

// SetGamificationService attaches the gamification service.
func (h *Handler) SetGamificationService(g *gamification.Service) {
	h.gamificationSvc = g
}

// SetMembershipService attaches the membership service for alphabet-completion
// flags.
func (h *Handler) SetMembershipService(m *membership.Service) {
	h.membershipSvc = m
}

// trackAlphabetLearning records the learn_alphabet gamification action and,
// when the full catalog for a language is viewed, marks the alphabet as
// completed so the beginner alphabet_master_* badges can trigger. Best-effort
// only — never fails the catalog read.
func (h *Handler) trackAlphabetLearning(c *gin.Context, lang string) {
	if h == nil {
		return
	}
	userID := c.GetInt64("userID")
	if h.gamificationSvc != nil {
		_, _, _, _ = h.gamificationSvc.RecordAction(userID, "learn_alphabet")
	}
	if h.membershipSvc != nil {
		if err := h.membershipSvc.SetAlphabetCompleted(userID, lang); err != nil {
			log.Printf("phonetics set alphabet completed (userID=%d, lang=%s): %v", userID, lang, err)
		}
	}
}

// GetAlphabet returns the alphabet/phonics catalog for a language.
// GET /api/phonetics/:lang/alphabet
func (h *Handler) GetAlphabet(c *gin.Context) {
	lang := c.Param("lang")
	cat := GetAlphabet(lang)
	if cat == nil {
		response.Error(c, http.StatusNotFound, "unsupported language: "+lang)
		return
	}
	h.trackAlphabetLearning(c, lang)
	response.Success(c, cat)
}

// GetTones returns the tone system for a language.
// GET /api/phonetics/:lang/tones
func (h *Handler) GetTones(c *gin.Context) {
	lang := c.Param("lang")
	cat := GetTones(lang)
	if cat == nil {
		response.Error(c, http.StatusNotFound, "no tones for language: "+lang)
		return
	}
	h.trackAlphabetLearning(c, lang)
	response.Success(c, cat)
}

// GetKana returns kana subsets for Japanese.
// GET /api/phonetics/ja/kana/:script (script = hiragana | katakana)
func (h *Handler) GetKana(c *gin.Context) {
	script := c.Param("script")
	if script != "hiragana" && script != "katakana" {
		response.Error(c, http.StatusBadRequest, "script must be hiragana or katakana")
		return
	}
	kana := GetKanaByScript(script)
	if kana == nil {
		kana = []Letter{}
	}
	name := "平假名 (Hiragana)"
	desc := "日语平假名，用于表示日语固有词汇和语法成分"
	if script == "katakana" {
		name = "片假名 (Katakana)"
		desc = "日语片假名，用于表示外来语和拟声词"
	}
	h.trackAlphabetLearning(c, "ja")
	response.Success(c, Category{
		Key:         script,
		Name:        name,
		Description: desc,
		Items:       kana,
	})
}
