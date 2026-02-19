package categorization

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	anthropic "github.com/liushuangls/go-anthropic/v2"
)

// AnthropicClient wraps the go-anthropic client for categorization.
type AnthropicClient struct {
	client *anthropic.Client
	model  anthropic.Model
}

// NewAnthropicClient creates a new Claude API client.
// Uses prompt caching beta for CoA list caching.
func NewAnthropicClient(apiKey string) *AnthropicClient {
	client := anthropic.NewClient(
		apiKey,
		anthropic.WithBetaVersion(anthropic.BetaPromptCaching20240731),
	)
	return &AnthropicClient{
		client: client,
		model:  anthropic.ModelClaude3Dot5Haiku20241022,
	}
}

// buildOutputSchema creates the JSON schema for structured output.
func buildOutputSchema() json.RawMessage {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"suggestions": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"transaction_id": map[string]interface{}{"type": "integer"},
						"coa_code":       map[string]interface{}{"type": "string"},
						"confidence":     map[string]interface{}{"type": "integer"},
						"reasoning":      map[string]interface{}{"type": "string"},
					},
					"required":             []string{"transaction_id", "coa_code", "confidence", "reasoning"},
					"additionalProperties": false,
				},
			},
		},
		"required":             []string{"suggestions"},
		"additionalProperties": false,
	}
	b, _ := json.Marshal(schema)
	return b
}

// ErrRateLimit indicates Claude returned a 429 rate limit error.
// The caller should decide whether to retry.
type ErrRateLimit struct {
	Err error
}

func (e *ErrRateLimit) Error() string {
	return fmt.Sprintf("rate limited: %v", e.Err)
}

func (e *ErrRateLimit) Unwrap() error {
	return e.Err
}

// Categorize sends a batch of transactions to Claude for categorization.
// Returns parsed suggestions or error.
func (ac *AnthropicClient) Categorize(ctx context.Context, coaListText string, userPrompt string) (*BatchResponse, error) {
	// 30-second timeout for the API call
	callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Build system parts with cache control on CoA list
	systemParts := []anthropic.MessageSystemPart{
		{
			Type: "text",
			Text: systemPromptText,
		},
		{
			Type: "text",
			Text: coaListText,
			CacheControl: &anthropic.MessageCacheControl{
				Type: anthropic.CacheControlTypeEphemeral,
			},
		},
	}

	resp, err := ac.client.CreateMessages(callCtx, anthropic.MessagesRequest{
		Model:       ac.model,
		MaxTokens:   4096,
		MultiSystem: systemParts,
		Messages: []anthropic.Message{
			anthropic.NewUserTextMessage(userPrompt),
		},
		OutputFormat: &anthropic.OutputFormat{
			Type:   anthropic.OutputFormatJsonSchema,
			Schema: buildOutputSchema(),
		},
	})
	if err != nil {
		// Check for rate limit error
		if reqErr, ok := err.(*anthropic.RequestError); ok && reqErr.StatusCode == 429 {
			log.Printf("[categorization] rate limited by Claude API")
			return nil, &ErrRateLimit{Err: err}
		}
		return nil, fmt.Errorf("claude API error: %w", err)
	}

	if len(resp.Content) == 0 {
		return nil, fmt.Errorf("empty response from Claude")
	}

	var result BatchResponse
	text := resp.Content[0].GetText()
	if text == "" {
		return nil, fmt.Errorf("no text content in Claude response")
	}
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		log.Printf("[categorization] raw Claude response: %s", text)
		return nil, fmt.Errorf("parse Claude response: %w", err)
	}
	return &result, nil
}
