package service

import (
	"bytes"
	"context"
	"fmt"
	"encoding/json"
	"net/http"
	"time"
	"io"

	"llminaire/internal/models"
	"llminaire/pkg/config"
)

type OpenAiAdapter struct {
	client *http.Client
	config config.ProviderConfig
}

func NewOpenAiAdapter(cfg config.ProviderConfig) *OpenAiAdapter {
	return &OpenAiAdapter{
		client: &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
		},
		config: cfg,
	}
}

type openAiRequest struct {
	Model       string           `json:"model"`
	Messages    []models.Message `json:"messages"`
	Temperature float32          `json:"temperature,omitempty"`
	MaxTokens   int              `json:"max_tokens,omitempty"`
	Stream      bool             `json:"stream,omitempty"`
}

type openAiResponse struct {
	Id      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int            `json:"index"`
		Message models.Message `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

func (a *OpenAiAdapter) SendRequest(ctx context.Context, req *models.LlmRequest) (*models.LlmResponse, error) {
	openAiReq := openAiRequest{
		Model:       req.Model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      false,
	}

	body, err := json.Marshal(openAiReq)

	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		a.config.BaseUrl+"/chat/completions", bytes.NewReader(body))

	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+a.config.ApiKey)

	resp, err := a.client.Do(httpReq)

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(bodyBytes))
	}

	var openAiResp openAiResponse 

	if err := json.NewDecoder(resp.Body).Decode(&openAiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	response := &models.LlmResponse{
		Id: openAiResp.ID, 
		Provider: models.ProviderOpenAi,
		Model: openAiResp.Model,
		Choices: make([]models.Choice, len(openAiResp.Choices)),
		Usage: models.Usage{
			PromptTokens: openAiResp.Usage.PromptTokens,
			CompletionTokens: openAiResp.Usage.CompletionTokens,
			TotalTokens: openAiResp.Usage.TotalTokens
		},
		CreatedAt: time.Now(),
	}

	for i, choice := range openAiResp.Choices {
		response.Choices[i] = models.Choice{
			Index: choice.Index,
			Message: choice.Message
		}
	}

	return response, nil

}

