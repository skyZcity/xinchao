package scene

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) List(c *gin.Context) {
	response.Success(c, List(c.Query("group")))
}

func (h *Handler) Get(c *gin.Context) {
	item, ok := Get(c.Param("key"))
	if !ok {
		response.Error(c, http.StatusNotFound, "scene not found")
		return
	}
	response.Success(c, item)
}
