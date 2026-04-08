package handler

import (
	"github.com/JordanMarcelino/go-gin-starter/internal/chat/service"
	"github.com/JordanMarcelino/go-gin-starter/internal/constant"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chatService service.ChatService
}

func NewChatHandler(chatService service.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
	}
}

func (h *ChatHandler) HandleWebSocket(ctx *gin.Context) {
	userID := h.getUserID(ctx)
	userName := ctx.Query("name")
	if userName == "" {
		userName = "Anonymous"
	}

	h.chatService.HandleWebSocket(ctx.Request.Context(), ctx.Writer, ctx.Request, userID, userName)
}

func (h *ChatHandler) getUserID(ctx *gin.Context) int64 {
	if id, exists := ctx.Get(constant.CTX_USER_ID); exists {
		if userID, ok := id.(int64); ok {
			return userID
		}
	}
	return 0
}
