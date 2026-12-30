package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"rag-blood/backend/internal/service"
)

type IngestController struct {
	ingest     *service.IngestService
	missingKey string
}

func NewIngestController(ingest *service.IngestService, missingKey string) *IngestController {
	return &IngestController{ingest: ingest, missingKey: missingKey}
}

func (c *IngestController) Store(ctx *gin.Context) {
	if c.ingest == nil {
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": c.missingKey})
		return
	}
	if err := c.ingest.Ingest(ctx.Request.Context()); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"ok": true})
}
