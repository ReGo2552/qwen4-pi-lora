package dataset

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qwen4-pi-lora/harness/internal/contract"
	"qwen4-pi-lora/harness/internal/task"
	"qwen4-pi-lora/harness/internal/trajectory"
)

func TestCurateFilesLeakageDedupAndQualityGates(t *testing.T) {
	tmp := t.TempDir()
	piContract := &contract.PiContract{
		ToolNames: []string{"read", "bash", "edit", "write"},
		Tools: []contract.ToolDefinition{
			{Type: "function", Function: contract.ToolFunctionDef{Name: "read", Parameters: json.RawMessage(`{"type":"object","required":["path"]}`)}},
			{Type: "function", Function: contract.ToolFunctionDef{Name: "edit", Parameters: json.RawMessage(`{"type":"object","required":["path","edits"]}`)}},
		},
	}

	evalTasks := []*task.Spec{
		{ID: "eval_0001", Prompt: "Fix the data race in rate limiter and add unit tests with go test race flag."},
	}

	makeRec := func(id, prompt, reasoning string, passed, withRead bool) trajectory.Record {
		msgs := []contract.ChatMessage{
			{Role: "system", Content: json.RawMessage(`"You are pi."`)},
			{Role: "user", Content: json.RawMessage(`"` + prompt + `"`)},
		}
		if withRead {
			msgs = append(msgs,
				contract.ChatMessage{
					Role:             "assistant",
					ReasoningContent: "Read a.go first.",
					ToolCalls: []contract.ToolCall{
						{ID: "c0", Type: "function", Function: contract.ToolCallFunction{Name: "read", Arguments: `{"path":"a.go"}`}},
					},
				},
				contract.ChatMessage{Role: "tool", ToolCallID: "c0", Name: "read", Content: json.RawMessage(`"package a"`)},
			)
		}
		msgs = append(msgs,
			contract.ChatMessage{
				Role:             "assistant",
				ReasoningContent: reasoning,
				ToolCalls: []contract.ToolCall{
					{ID: "c1", Type: "function", Function: contract.ToolCallFunction{Name: "edit", Arguments: `{"path":"a.go","edits":[{"oldText":"x","newText":"y"}]}`}},
				},
			},
			contract.ChatMessage{Role: "tool", ToolCallID: "c1", Name: "edit", Content: json.RawMessage(`"Successfully replaced 1 block(s) in a.go."`)},
			contract.ChatMessage{Role: "assistant", Content: json.RawMessage(`"Done."`)},
		)
		return trajectory.Record{
			TaskID:   id,
			Category: "go",
			Source:   "astra-replay",
			Model:    "gpt-6.2-astra-max",
			Passed:   passed,
			Messages: msgs,
		}
	}

	rawPath := filepath.Join(tmp, "raw.jsonl")
	outPath := filepath.Join(tmp, "curated.jsonl")

	records := []trajectory.Record{
		makeRec("train_0001", "Implement thread-safe TTL cache with eviction in Go.", "Inspect and patch.", true, true),                                       // keep
		makeRec("train_0001", "Implement thread-safe TTL cache with eviction in Go.", "Inspect and patch.", true, true),                                       // drop: duplicate
		makeRec("eval_0001", "Different prompt but colliding eval ID.", "Short.", true, true),                                                               // drop: eval_id_leakage
		makeRec("train_0002", "Fix the data race in rate limiter and add unit tests with go test race flag.", "Short.", true, true),                         // drop: eval_prompt_leakage
		makeRec("train_0003", "Build a clean CSV aggregator in Go.", strings.Repeat("thinking ", 500), true, true),                                          // drop: bloated_reasoning
		makeRec("train_0004", "Fix parser edge case.", "Short.", false, true),                                                                               // drop: not_passed
		makeRec("train_0005", "Add mutex to map.", "Исправить 竞争 в map.", true, true),                                                                      // drop: cjk_leakage
		makeRec("train_0006", "Blindly edit file without reading.", "Short.", true, false),                                                                  // drop: blind_write
	}

	f, err := os.Create(rawPath)
	if err != nil {
		t.Fatal(err)
	}
	enc := json.NewEncoder(f)
	for _, r := range records {
		_ = enc.Encode(r)
	}
	f.Close()

	stats, err := CurateFiles([]string{rawPath}, outPath, piContract, evalTasks, CurateOptions{
		MaxEstTokens:        16384,
		MaxReasoningPerTurn: 500,
		MaxAssistantTurns:   10,
		RequirePassed:       true,
		RequireToolCall:     true,
		DisallowCJK:         true,
		DisallowBlindWrite:  true,
	})
	if err != nil {
		t.Fatalf("CurateFiles: %v", err)
	}
	if stats.KeptTotal != 1 || stats.DroppedTotal != 7 {
		t.Fatalf("expected kept=1 dropped=7, got kept=%d dropped=%d reasons=%v", stats.KeptTotal, stats.DroppedTotal, stats.DropReasons)
	}
	for _, expectedReason := range []string{"duplicate", "eval_id_leakage", "eval_prompt_leakage", "bloated_reasoning", "not_passed", "cjk_leakage", "blind_write"} {
		if stats.DropReasons[expectedReason] != 1 {
			t.Fatalf("expected drop reason %q == 1, got %v", expectedReason, stats.DropReasons)
		}
	}
}
