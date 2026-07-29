package phonetics

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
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
	response.Success(c, kana)
}
