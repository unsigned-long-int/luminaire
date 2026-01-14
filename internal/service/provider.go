package service

import (
	"context"
	"llminaire/internal/models"
)

type ProviderAdapter interface {
	SendRequest(ctx context.Context, req *models.LlmRequest) (*models.LlmResponse, error)
	StreamRequest(ctx context.Context, req *models.LlmRequest) (<-chan string, error)
	CalculateCost(model string, usage models.Usage) float64
}
