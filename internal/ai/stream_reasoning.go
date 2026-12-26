package ai

import "context"

// GenerateStream keeps the original streaming API used by callers that do not
// need the model's reasoning trace.
func (c *Client) GenerateStream(ctx context.Context, req GenerateRequest,
	onItem func(DomainCandidate) error) (Usage, error) {
	return c.generateStream(ctx, req, onItem, nil)
}

// GenerateStreamWithReasoning emits both complete domains and reasoning chunks
// as they arrive from the SSE stream.
func (c *Client) GenerateStreamWithReasoning(ctx context.Context, req GenerateRequest,
	onItem func(DomainCandidate) error, onReasoning func(string)) (Usage, error) {
	return c.generateStream(ctx, req, onItem, onReasoning)
}
