package llmrouter

import (
	"context"
	"encoding/json"
	"time"
)

const (
	TimeoutWait      = 10 * time.Minute
	TimeoutHTTPShort = 15 * time.Second
	TimeoutHTTPLong  = 15 * time.Minute
	IntervalBackoff  = 5 * time.Second
	ExpiryToken      = time.Hour
	ExpirySafety     = 60 * time.Second
)

type Agent interface {
	Name() string
	Send(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (*Output, int, error)
}

type StreamAgent interface {
	SendStream(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (<-chan StreamEvent, error)
}

type StreamEventType string

const (
	StreamEventText      StreamEventType = "text"
	StreamEventReasoning StreamEventType = "reasoning"
	StreamEventToolCall  StreamEventType = "tool_call"
	StreamEventUsage     StreamEventType = "usage"
	StreamEventDone      StreamEventType = "done"
	StreamEventError     StreamEventType = "error"
)

type ToolCallDelta struct {
	Index            int
	ID               string
	Name             string
	Arguments        string
	ThoughtSignature string
}

type StreamEvent struct {
	Type           StreamEventType
	TextDelta      string
	ReasoningDelta string
	ToolCall       *ToolCallDelta
	Usage          *Usage
	FinishReason   string
	Err            error
}

type Config struct {
	Model   string
	APIKey  string
	Token   any
	BaseURL string
	Prefix  string

	// * claude code
	EnableBinary bool
	StateDir     string

	// * cloudflare
	AccountID string
	GatewayID string
	Thinking  *bool
	Efforts   []string
	Endpoints []string
}

type Models struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

type CopilotModels struct {
	Data []struct {
		ID                 string   `json:"id"`
		ModelPickerEnabled bool     `json:"model_picker_enabled"`
		SupportedEndpoints []string `json:"supported_endpoints"`
		Capabilities       struct {
			Type     string `json:"type"`
			Supports struct {
				ReasoningEffort []string `json:"reasoning_effort"`
			} `json:"supports"`
		} `json:"capabilities"`
		Policy struct {
			State string `json:"state"`
		} `json:"policy"`
	} `json:"data"`
}

type MistralModels struct {
	Data []struct {
		ID           string `json:"id"`
		Capabilities struct {
			CompletionChat bool `json:"completion_chat"`
			Reasoning      bool `json:"reasoning"`
		} `json:"capabilities"`
	} `json:"data"`
}

type GeminiModels struct {
	Models []struct {
		Name                       string   `json:"name"`
		SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
		Thinking                   bool     `json:"thinking"`
	} `json:"models"`
}

type ModelInfo struct {
	ID        string   `json:"id"`
	Thinking  bool     `json:"thinking"`
	Efforts   []string `json:"efforts,omitempty"`
	Endpoints []string `json:"endpoints,omitempty"`
}

type CloudFlareModels struct {
	Result []struct {
		Name string `json:"name"`
		Task struct {
			Name string `json:"name"`
		} `json:"task"`
	} `json:"result"`
}

type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type Message struct {
	Role             string     `json:"role"`
	Content          any        `json:"content,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID       string     `json:"tool_call_id,omitempty"`
}

func StripReasoning(messages []Message) []Message {
	out := make([]Message, len(messages))
	for i, m := range messages {
		m.ReasoningContent = ""
		out[i] = m
	}
	return out
}

type ContentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

type CopilotToken struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	Scope       string    `json:"scope"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type CopilotRefreshToken struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
}

type GrokToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (t *GrokToken) Expired() bool {
	return time.Now().After(t.ExpiresAt.Add(-ExpirySafety))
}

type CodexToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	IDToken      string    `json:"id_token"`
	AccountID    string    `json:"account_id"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (t *CodexToken) Expired() bool {
	return time.Now().After(t.ExpiresAt.Add(-ExpirySafety))
}

type ToolCall struct {
	ID               string           `json:"id"`
	Type             string           `json:"type"`
	Function         ToolCallFunction `json:"function"`
	ThoughtSignature string           `json:"thought_signature,omitempty"` // Gemini thinking models
}

type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type Output struct {
	Choices     []OutputChoices `json:"choices"`
	Usage       Usage           `json:"usage"`
	ServiceTier string          `json:"service_tier,omitempty"`
	Error       *struct {
		Message string      `json:"message"`
		Type    string      `json:"type"`
		Code    json.Number `json:"code"`
	} `json:"error,omitempty"`
}

type OutputChoices struct {
	Message      Message `json:"message"`
	Delta        Message `json:"delta"`
	FinishReason string  `json:"finish_reason,omitempty"`
}

type Usage struct {
	Input       int `json:"input_tokens"`
	Output      int `json:"output_tokens"`
	CacheCreate int `json:"cache_creation_input_tokens,omitempty"`
	CacheRead   int `json:"cache_read_input_tokens,omitempty"`
}

type UsageRemaining struct {
	FiveHour *float64 `json:"five_hour,omitempty"`
	Week     *float64 `json:"week,omitempty"`
	Balance  *float64 `json:"balance,omitempty"`
	Total    *float64 `json:"total,omitempty"`
}

func (u *Usage) UnmarshalJSON(data []byte) error {
	var raw struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		PromptTokens             int `json:"prompt_tokens"`
		CompletionTokens         int `json:"completion_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		PromptTokensDetails      struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	cached := raw.CacheReadInputTokens + raw.PromptTokensDetails.CachedTokens
	u.Input = raw.InputTokens + raw.PromptTokens - raw.PromptTokensDetails.CachedTokens
	u.Output = raw.OutputTokens + raw.CompletionTokens
	u.CacheCreate = raw.CacheCreationInputTokens
	u.CacheRead = cached
	return nil
}
