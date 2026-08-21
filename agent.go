package main

import (
	"context"
	"fmt"
)

type agent struct {
	model model
	tools *tools
}

type agentResult struct {
	Answer string       `json:"answer"`
	Steps  []toolResult `json:"steps,omitempty"`
	Usage  usage        `json:"usage"`
}

func newAgent(model model, tools *tools) *agent {
	return &agent{model: model, tools: tools}
}

// run supports a direct answer or one tool call followed by an answer.
func (a *agent) run(ctx context.Context, question string) (agentResult, error) {
	response, err := a.model.next(ctx, question, nil)
	if err != nil {
		return agentResult{}, fmt.Errorf("call model: %w", err)
	}

	result := agentResult{Usage: response.Usage}
	if response.Answer != "" {
		result.Answer = response.Answer
		return result, nil
	}
	if response.ToolCall == nil {
		return agentResult{}, fmt.Errorf("model returned neither an answer nor a tool call")
	}

	output, err := a.tools.run(ctx, *response.ToolCall)
	if err != nil {
		return agentResult{}, fmt.Errorf("run %s tool: %w", response.ToolCall.Name, err)
	}
	result.Steps = append(result.Steps, toolResult{Call: *response.ToolCall, Output: output})

	response, err = a.model.next(ctx, question, result.Steps)
	if err != nil {
		return agentResult{}, fmt.Errorf("call model after tool: %w", err)
	}
	result.Usage.add(response.Usage)
	if response.Answer == "" {
		return agentResult{}, fmt.Errorf("model did not return an answer after one tool call")
	}

	result.Answer = response.Answer
	return result, nil
}
