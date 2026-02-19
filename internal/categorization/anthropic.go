// Package categorization provides AI-powered transaction categorization.
// This file ensures the go-anthropic dependency is retained in go.mod.
// Full implementation will be added in subsequent plans (04-02, 04-03).
package categorization

import (
	anthropic "github.com/liushuangls/go-anthropic/v2"
)

// ModelHaiku35 is the model identifier for Claude 3.5 Haiku.
const ModelHaiku35 = "claude-3-5-haiku-20241022"

// NewClient creates a new Anthropic API client.
func NewClient(apiKey string) *anthropic.Client {
	return anthropic.NewClient(apiKey)
}
