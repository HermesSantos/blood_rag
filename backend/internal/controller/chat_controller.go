package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"rag-blood/backend/internal/dto"
	"rag-blood/backend/internal/model"
	"rag-blood/backend/internal/service"
)

type ChatController struct {
	chat       *service.ChatService
	missingKey string
}

func NewChatController(chat *service.ChatService, missingKey string) *ChatController {
	return &ChatController{chat: chat, missingKey: missingKey}
}

func (c *ChatController) Store(ctx *gin.Context) {
	if c.chat == nil {
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": c.missingKey})
		return
	}

	var req dto.ChatRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Normalize()
	if !req.Valid() {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
		return
	}

	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Status(http.StatusOK)
	ctx.Writer.Flush()

	err := c.chat.Ask(ctx.Request.Context(), req.Message, req.History, func(hits []model.Hit) error {
		ctx.SSEvent("sources", hits)
		ctx.Writer.Flush()
		return nil
	}, func(token string) error {
		ctx.SSEvent("token", gin.H{"text": token})
		ctx.Writer.Flush()
		return nil
	})
	if err != nil {
		ctx.SSEvent("error", gin.H{"error": err.Error()})
		ctx.Writer.Flush()
		return
	}
	ctx.SSEvent("done", gin.H{})
	ctx.Writer.Flush()
}
