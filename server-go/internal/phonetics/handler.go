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
	if kana == nil {
		kana = []Letter{}
	}
	name := "平假名 (Hiragana)"
	desc := "日语平假名，用于表示日语固有词汇和语法成分"
	if script == "katakana" {
		name = "片假名 (Katakana)"
		desc = "日语片假名，用于表示外来语和拟声词"
	}
	response.Success(c, Category{
		Key:         script,
		Name:        name,
		Description: desc,
		Items:       kana,
	})
}
