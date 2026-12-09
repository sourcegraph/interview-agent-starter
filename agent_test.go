package main

import (
	"context"
	"testing"
)

func TestAgentAnswersAfterOneToolCall(t *testing.T) {
	agent := newAgent(scriptedModel{}, newTools("sample-repo"))

	result, err := agent.run(context.Background(), "Where is ErrUnauthorized defined?")
	if err != nil {
		t.Fatal(err)
	}
	if want := "ErrUnauthorized is defined in auth/errors.go. [auth/errors.go:5]"; result.Answer != want {
		t.Fatalf("answer = %q, want %q", result.Answer, want)
	}
	if len(result.Steps) != 1 {
		t.Fatalf("steps = %d, want 1", len(result.Steps))
	}
	if result.Steps[0].Call.Name != "search" {
		t.Fatalf("tool = %q, want search", result.Steps[0].Call.Name)
	}
	if want := "var ErrUnauthorized"; result.Steps[0].Call.Query != want {
		t.Fatalf("query = %q, want %q", result.Steps[0].Call.Query, want)
	}
}

func TestToolsRejectPathOutsideRoot(t *testing.T) {
	tools := newTools("sample-repo")
	_, err := tools.run(context.Background(), toolCall{
		Name:  "read_file",
		Path:  "../go.mod",
		Start: 1,
		End:   10,
	})
	if err == nil {
		t.Fatal("read_file unexpectedly allowed a path outside the repository")
	}
}
