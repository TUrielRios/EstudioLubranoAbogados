package ai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
	"github.com/openai/openai-go/v2/shared"
)

// Client is the only file in this package that imports the OpenAI SDK —
// everything else in internal/ai works with plain Go types, so switching
// providers later touches only this file.
type Client struct {
	inner openai.Client
	model shared.ChatModel
}

// NewClient returns nil if apiKey is empty — callers must check IsConfigured
// before using it. This matches internal/calendar's Provider/Noop pattern
// but is simpler here since there's only one method that matters.
func NewClient(apiKey, model string) *Client {
	if apiKey == "" {
		return nil
	}
	chatModel := shared.ChatModel(model)
	if chatModel == "" {
		chatModel = shared.ChatModelGPT5Nano
	}
	return &Client{
		inner: openai.NewClient(option.WithAPIKey(apiKey)),
		model: chatModel,
	}
}

// Complete sends one chat-completion request. The caller (service.go) owns
// the tool-calling loop — this method is a thin, stateless wrapper.
func (c *Client) Complete(ctx context.Context, messages []openai.ChatCompletionMessageParamUnion, tools []openai.ChatCompletionToolUnionParam) (*openai.ChatCompletion, error) {
	params := openai.ChatCompletionNewParams{
		Model:    c.model,
		Messages: messages,
	}
	if len(tools) > 0 {
		params.Tools = tools
	}

	resp, err := c.inner.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("openai chat completion: %w", err)
	}
	return resp, nil
}
