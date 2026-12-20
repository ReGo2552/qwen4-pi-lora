package trajectory

import (
	"encoding/json"
	"testing"

	"qwen4-pi-lora/harness/internal/contract"
)

func TestValidateAndMetrics(t *testing.T) {
	piContract := &contract.PiContract{
		ToolNames: []string{"read", "bash", "edit", "write"},
	}

	rec := Record{
		TaskID:   "go_0001",
		Category: "go",
		Source:   "astra",
		Model:    "astra-6.3-max",
		Passed:   true,
		Messages: []contract.ChatMessage{
			{Role: "system", Content: json.RawMessage(`"You are pi."`)},
			{Role: "user", Content: json.RawMessage(`"Fix race in limiter.go"`)},
			{
				Role:             "assistant",
				ReasoningContent: "Read limiter.go first.",
				ToolCalls: []contract.ToolCall{
					{ID: "c1", Type: "function", Function: contract.ToolCallFunction{Name: "edit", Arguments: `{"path":"limiter.go","edits":[{"oldText":"x","newText":"y"}]}`}},
				},
			},
			{Role: "tool", ToolCallID: "c1", Name: "edit", Content: json.RawMessage(`"Error: could not find exact match in limiter.go"`)},
			{
				Role:             "assistant",
				ReasoningContent: "Retry edit with exact snippet.",
				ToolCalls: []contract.ToolCall{
					{ID: "c2", Type: "function", Function: contract.ToolCallFunction{Name: "edit", Arguments: `{"path":"limiter.go","edits":[{"oldText":"a","newText":"b"}]}`}},
				},
			},
			{Role: "tool", ToolCallID: "c2", Name: "edit", Content: json.RawMessage(`"Successfully replaced text in limiter.go"`)},
			{Role: "assistant", Content: json.RawMessage(`"Fixed and verified."`)},
		},
	}

	if issues := Validate(&rec, piContract); len(issues) != 0 {
		t.Fatalf("expected valid trajectory, got issues: %v", issues)
	}
	m := ComputeMetrics(rec.Messages, rec.Passed)
	if m.EditCalls != 2 || m.EditErrors != 1 || m.EditFirstTryRate != 0.5 {
		t.Fatalf("unexpected edit metrics: %+v", m)
	}
	if !m.HasRecovery {
		t.Fatalf("expected HasRecovery=true")
	}
}
