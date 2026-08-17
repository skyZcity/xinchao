package listening

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

// Handler serves listening-comprehension exercise generation.
type Handler struct {
	gen *Generator
}

func NewHandler(gen *Generator) *Handler {
	return &Handler{gen: gen}
}

// GetExercises returns GET /api/listening/exercise — a set of listening
// comprehension questions generated from the grammar catalog and flashcard
// decks for the requested language. No LLM call is made; exercises are built
// deterministically from existing study data, so they're fast and work offline.
//
// Query params:
//
//	lang   — language code (vi|ja|en), required
//	type   — exercise type: "multiple_choice" (default) or "dictation"
//	count  — number of exercises to generate (default 5, max 20)
func (h *Handler) GetExercises(c *gin.Context) {
	lang := c.Param("lang")
	if lang != "vi" && lang != "ja" && lang != "en" {
		response.Error(c, http.StatusBadRequest, "lang 必须是 vi、ja 或 en")
		return
	}

	typ := c.DefaultQuery("type", TypeMultipleChoice)
	if typ != TypeMultipleChoice && typ != TypeDictation {
		response.Error(c, http.StatusBadRequest, "type 必须是 multiple_choice 或 dictation")
		return
	}

	count := 5
	if n, err := strconv.Atoi(c.DefaultQuery("count", "5")); err == nil && n > 0 && n <= 20 {
		count = n
	}

	exercises := h.gen.Generate(lang, typ, count)
	if len(exercises) == 0 {
		response.Error(c, http.StatusNotFound, "该语言暂无足够的听力练习素材，请先学习词汇或语法")
		return
	}

	response.Success(c, gin.H{
		"exercises": exercises,
		"lang":      lang,
		"type":      typ,
		"count":     len(exercises),
	})
}
