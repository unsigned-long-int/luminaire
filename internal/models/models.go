package models

import "time"

type Tenant struct {
	Id        string    `json:"id" db: "id"`
	Name      string    `json:"name" db:"name"`
	ApiKey    string    `json:"-" db:"api_key"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	IsActive  bool      `json:"is_active" db:"is_active"`
}

type Provider string

const (
	ProviderOpenAi    Provider = "openai"
	ProviderAnthropic Provider = "anthropic"
	ProviderAzure     Provider = "azure"
)

type LlmRequest struct {
	TenantId    string                 `json:"-"`
	Provider    Provider               `json:"provider"`
	Model       string                 `json:"model"`
	Messages    []Message              `json:"messages"`
	Temperature float32                `json:"temperature,omitempty"`
	MaxTokens   int                    `json:"max_tokens,omitempty"`
	Stream      bool                   `json:"stream,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LlmResponse struct {
	Id        string    `json:"id"`
	Provider  Provider  `json:"provider"`
	Model     string    `json:"model"`
	Choices   []Choice  `json:"choices"`
	Usage     Usage     `json:"usage"`
	CreatedAt time.Time `json:"created_at"`
}

type Choice struct {
	Index   int     `json:"index"`
	Message Message `json:"message"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type UsageLog struct {
	Id               string    `db:"id"`
	TenantId         string    `db:"tenant_id"`
	Provider         Provider  `db:"provider"`
	Model            string    `db:"model"`
	PromptTokens     int       `db:"prompt_tokens"`
	CompletionTokens int       `db:"completion_tokens"`
	TotalTokens      int       `db:"total_tokens"`
	Cost             float64   `db:"cost"`
	Latency          int64     `db:"latency"`
	Status           string    `db:"status"`
	CreatedAt        time.Time `db:"created_at"`
}
