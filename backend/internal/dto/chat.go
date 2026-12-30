package dto

import (
	"strings"

	"rag-blood/backend/internal/model"
)

type ChatRequest struct {
	Message string       `json:"message"`
	History []model.Turn `json:"history"`
}

func (r *ChatRequest) Normalize() {
	r.Message = strings.TrimSpace(r.Message)
}

func (r ChatRequest) Valid() bool {
	return r.Message != ""
}
