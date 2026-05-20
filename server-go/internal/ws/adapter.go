package ws

import (
	"errors"
	"net/http"

	socketio "github.com/zishang520/socket.io"
	"github.com/gin-gonic/gin"
)

var ErrAuthRequired = errors.New("authentication required")

func NewServer() *socketio.Server {
	opts := &socketio.ServerOpts{
		Transports: []string{"websocket"},
	}
	server := socketio.NewServer(opts)
	return server
}

func GinAdapter(server *socketio.Server) gin.HandlerFunc {
	return func(c *gin.Context) {
		server.ServeHTTP(c.Writer, c.Request)
	}
}
