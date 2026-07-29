package grammar

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// ListGrammar returns grammar points for a language.
// GET /api/grammar/:lang/points?level=beginner&topic=particles
func (h *Handler) ListGrammar(c *gin.Context) {
	lang := c.Param("lang")
	level := c.Query("level")
	topic := c.Query("topic")

	points := ListFiltered(lang, level, topic)
	if points == nil {
		response.Error(c, http.StatusNotFound, "unsupported language: "+lang)
		return
	}
	response.Success(c, points)
}

// GetGrammar returns a single grammar point.
// GET /api/grammar/:lang/points/:id
func (h *Handler) GetGrammar(c *gin.Context) {
	lang := c.Param("lang")
	id := c.Param("id")

	point := Get(lang, id)
	if point == nil {
		response.Error(c, http.StatusNotFound, "grammar point not found")
		return
	}
	response.Success(c, point)
}
