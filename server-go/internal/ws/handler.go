package ws

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/xinchao/server-go/internal/chat"
	"github.com/xinchao/server-go/pkg/jwt"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

type Handler struct {
	chatService *chat.Service
	jwtSecret   string
	mu          sync.RWMutex
	userIDs     map[socketio.SocketId]int64
}

func NewHandler(chatService *chat.Service, jwtSecret string) *Handler {
	return &Handler{
		chatService: chatService,
		jwtSecret:   jwtSecret,
		userIDs:     make(map[socketio.SocketId]int64),
	}
}

func (h *Handler) Register(server *socketio.Server) {
	server.On("connection", func(args ...any) {
		socket := args[0].(*socketio.Socket)

		token := socket.Request().Request().URL.Query().Get("token")
		if token == "" {
			socket.Emit("chat:error", map[string]string{"message": "authentication required"})
			socket.Disconnect(true)
			return
		}

		claims, err := jwt.ParseToken(h.jwtSecret, token)
		if err != nil {
			socket.Emit("chat:error", map[string]string{"message": "authentication required"})
			socket.Disconnect(true)
			return
		}

		h.mu.Lock()
		h.userIDs[socket.Id()] = claims.UserID
		h.mu.Unlock()
		log.Printf("socket connected: user %d", claims.UserID)

		socket.On("chat:message", func(args ...any) {
			userID := h.getUserID(socket.Id())
			if userID == 0 {
				socket.Emit("chat:error", map[string]string{"message": "unauthorized"})
				return
			}

			msg, ok := args[0].(string)
			if !ok {
				socket.Emit("chat:error", map[string]string{"message": "invalid message format"})
				return
			}

			var req struct {
				ConversationID int64  `json:"conversation_id"`
				Message        string `json:"message"`
			}
			if err := json.Unmarshal([]byte(msg), &req); err != nil {
				socket.Emit("chat:error", map[string]string{"message": "invalid request"})
				return
			}

			if req.ConversationID <= 0 {
				socket.Emit("chat:error", map[string]string{"message": "invalid conversation_id"})
				return
			}
			if len(req.Message) == 0 || len(req.Message) > 2000 {
				socket.Emit("chat:error", map[string]string{"message": "message must be 1-2000 characters"})
				return
			}

			go h.handleStream(socket, userID, req.ConversationID, req.Message)
		})

		socket.On("disconnect", func(args ...any) {
			reason := ""
			if len(args) > 0 {
				reason, _ = args[0].(string)
			}
			h.mu.Lock()
			delete(h.userIDs, socket.Id())
			h.mu.Unlock()
			log.Printf("socket disconnected: %s", reason)
		})
	})
}

func (h *Handler) getUserID(id socketio.SocketId) int64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.userIDs[id]
}

func (h *Handler) handleStream(socket *socketio.Socket, userID, convID int64, message string) {
	_, err := h.chatService.SendMessageStream(userID, convID, message, func(chunk chat.StreamChunk) {
		switch chunk.Type {
		case "token":
			socket.Emit("chat:token", map[string]string{"content": chunk.Content})
		case "done":
			if chunk.FullResponse != nil {
				socket.Emit("chat:done", chunk.FullResponse)
			}
		case "error":
			socket.Emit("chat:error", map[string]string{"message": chunk.Message})
		}
	})

	if err != nil {
		socket.Emit("chat:error", map[string]string{"message": err.Error()})
	}
}
