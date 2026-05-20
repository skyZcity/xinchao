package ws

import (
	"encoding/json"
	"log"

	socketio "github.com/zishang520/socket.io"
	"github.com/xinchao/server-go/internal/chat"
	"github.com/xinchao/server-go/pkg/jwt"
)

type Handler struct {
	chatService *chat.Service
	jwtSecret   string
}

func NewHandler(chatService *chat.Service, jwtSecret string) *Handler {
	return &Handler{chatService: chatService, jwtSecret: jwtSecret}
}

func (h *Handler) Register(server *socketio.Server) {
	server.OnConnect("/", func(conn socketio.Conn) error {
		token := conn.URL().Query().Get("token")
		if token == "" {
			return ErrAuthRequired
		}

		userID, err := jwt.ParseToken(h.jwtSecret, token)
		if err != nil {
			return ErrAuthRequired
		}

		conn.SetContext(userID)
		log.Printf("socket connected: user %d", userID)
		return nil
	})

	server.OnEvent("/", "chat:message", func(conn socketio.Conn, msg string) string {
		userID, ok := conn.Context().(int64)
		if !ok {
			conn.Emit("chat:error", map[string]string{"message": "unauthorized"})
			return ""
		}

		var req struct {
			ConversationID int64  `json:"conversation_id"`
			Message        string `json:"message"`
		}
		if err := json.Unmarshal([]byte(msg), &req); err != nil {
			conn.Emit("chat:error", map[string]string{"message": "invalid request"})
			return ""
		}

		go h.handleStream(conn, userID, req.ConversationID, req.Message)
		return ""
	})

	server.OnDisconnect("/", func(conn socketio.Conn, reason string) {
		log.Printf("socket disconnected: %s", reason)
	})
}

func (h *Handler) handleStream(conn socketio.Conn, userID, convID int64, message string) {
	_, err := h.chatService.SendMessageStream(userID, convID, message, func(chunk chat.StreamChunk) {
		switch chunk.Type {
		case "token":
			conn.Emit("chat:token", map[string]string{"content": chunk.Content})
		case "done":
			if chunk.FullResponse != nil {
				conn.Emit("chat:done", chunk.FullResponse)
			}
		case "error":
			conn.Emit("chat:error", map[string]string{"message": chunk.Message})
		}
	})

	if err != nil {
		conn.Emit("chat:error", map[string]string{"message": err.Error()})
	}
}
