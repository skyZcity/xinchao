package ws

import (
	"errors"

	"github.com/gin-gonic/gin"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
	"github.com/zishang520/socket.io/v3/pkg/types"
)

var ErrAuthRequired = errors.New("authentication required")

func NewServer() *socketio.Server {
	opts := socketio.DefaultServerOptions()
	opts.SetTransports(types.NewSet(socketio.WebSocket))
	return socketio.NewServer(nil, opts)
}

func GinAdapter(server *socketio.Server) gin.HandlerFunc {
	handler := server.ServeHandler(nil)
	return func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}
}
