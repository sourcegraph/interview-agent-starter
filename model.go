package main

import (
	"context"
	"fmt"
	"strings"
)

type model interface {
	next(ctx context.Context, question string, results []toolResult) (modelResponse, error)
}

type modelResponse struct {
	Answer   string
	ToolCall *toolCall
	Usage    usage
}

type usage struct {
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
}

func (u *usage) add(other usage) {
	u.InputTokens += other.InputTokens
	u.OutputTokens += other.OutputTokens
	u.CostUSD += other.CostUSD
}

// scriptedModel stands in for a hosted model so the interview is deterministic
// and does not require credentials.
// Its responses exercise the same model boundary as a production implementation.
type scriptedModel struct{}

func (scriptedModel) next(ctx context.Context, question string, results []toolResult) (modelResponse, error) {
	if err := ctx.Err(); err != nil {
		return modelResponse{}, err
	}

	baseUsage := usage{InputTokens: 80 + len(results)*40, OutputTokens: 18, CostUSD: 0.0001}
	lowerQuestion := strings.ToLower(question)

	switch {
	case strings.Contains(lowerQuestion, "loop"):
		return toolResponse(toolCall{Name: "search", Query: "symbolThatDoesNotExist"}, baseUsage), nil
	case strings.Contains(lowerQuestion, "unknown tool"):
		return toolResponse(toolCall{Name: "browse_the_internet"}, baseUsage), nil
	case strings.Contains(lowerQuestion, "unauthorized"):
		if len(results) == 0 {
			return toolResponse(toolCall{Name: "search", Query: "var ErrUnauthorized"}, baseUsage), nil
		}
		return modelResponse{
			Answer: "ErrUnauthorized is defined in auth/errors.go. [auth/errors.go:5]",
			Usage:  baseUsage,
		}, nil
	case strings.Contains(lowerQuestion, "authentication") || strings.Contains(lowerQuestion, "bearer"):
		switch len(results) {
		case 0:
			return toolResponse(toolCall{Name: "search", Query: "func Authenticate"}, baseUsage), nil
		case 1:
			return toolResponse(toolCall{Name: "read_file", Path: "auth/middleware.go", Start: 1, End: 40}, baseUsage), nil
		default:
			return modelResponse{
				Answer: "Authenticate reads the Authorization header and requires a Bearer prefix before validating the token. [auth/middleware.go:10-15]",
				Usage:  baseUsage,
			}, nil
		}
	default:
		return modelResponse{
			Answer: fmt.Sprintf("The demo model does not know how to research %q.", question),
			Usage:  baseUsage,
		}, nil
	}
}

func toolResponse(call toolCall, modelUsage usage) modelResponse {
	return modelResponse{ToolCall: &call, Usage: modelUsage}
}
