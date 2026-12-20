package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func TestExtractContractAndMockProxy(t *testing.T) {
	tmp := t.TempDir()
	contractPath := filepath.Join(tmp, "pi_contract.json")

	proxy, err := NewRecordingProxy(ProxyOptions{
		ListenAddr:   "127.0.0.1:0",
		MockMode:     true,
		PiVersion:    "1.9.0",
		CaptureDir:   tmp,
		ContractPath: contractPath,
		StoreRawReq:  true,
	})
	if err != nil {
		t.Fatalf("NewRecordingProxy: %v", err)
	}
	addr, err := proxy.Start()
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = proxy.Shutdown(ctx)
	}()

	reqPayload := map[string]any{
		"model":            "qwen4-35b-a3b-nvfp4",
		"stream":           true,
		"reasoning_effort": "medium",
		"messages": []map[string]any{
			{"role": "system", "content": "You are pi coding agent."},
			{"role": "user", "content": "Say OK"},
		},
		"tools": []map[string]any{
			{
				"type": "function",
				"function": map[string]any{
					"name":        "read",
					"description": "Read file",
					"parameters":  map[string]any{"type": "object"},
				},
			},
			{
				"type": "function",
				"function": map[string]any{
					"name":        "edit",
					"description": "Edit file",
					"parameters":  map[string]any{"type": "object"},
				},
			},
		},
	}
	body, _ := json.Marshal(reqPayload)

	resp, err := http.Post("http://"+addr+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST /v1/chat/completions: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if _, err := io.ReadAll(resp.Body); err != nil {
		t.Fatalf("read response body: %v", err)
	}

	c, err := LoadContract(contractPath)
	if err != nil {
		t.Fatalf("LoadContract: %v", err)
	}
	if c.SystemPrompt != "You are pi coding agent." {
		t.Fatalf("unexpected system prompt: %q", c.SystemPrompt)
	}
	if len(c.ToolNames) != 2 || c.ToolNames[0] != "read" || c.ToolNames[1] != "edit" {
		t.Fatalf("unexpected tool names: %v", c.ToolNames)
	}
	turns := proxy.Turns()
	if len(turns) != 1 || turns[0].Assistant == nil || turns[0].Assistant.Content != "CONTRACT_CAPTURED_OK" {
		t.Fatalf("unexpected recorded turn: %+v", turns)
	}
}

func TestParseSSEResponseWithReasoningAndToolCalls(t *testing.T) {
	sse := "" +
		`data: {"choices":[{"delta":{"reasoning_content":"Check main.go first."},"finish_reason":null}]}` + "\n\n" +
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"read","arguments":"{\"path\":"}}]},"finish_reason":null}]}` + "\n\n" +
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"main.go\"}"}}]},"finish_reason":"tool_calls"}]}` + "\n\n" +
		`data: {"choices":[],"usage":{"prompt_tokens":500,"completion_tokens":42,"total_tokens":542}}` + "\n\n" +
		"data: [DONE]\n\n"

	turn, err := ParseResponse("text/event-stream", []byte(sse))
	if err != nil {
		t.Fatalf("ParseResponse: %v", err)
	}
	if turn.ReasoningField != "reasoning_content" || turn.ReasoningContent != "Check main.go first." {
		t.Fatalf("unexpected reasoning: field=%q content=%q", turn.ReasoningField, turn.ReasoningContent)
	}
	if len(turn.ToolCalls) != 1 || turn.ToolCalls[0].Function.Name != "read" || turn.ToolCalls[0].Function.Arguments != `{"path":"main.go"}` {
		t.Fatalf("unexpected tool calls: %+v", turn.ToolCalls)
	}
	if turn.Usage == nil || turn.Usage.TotalTokens != 542 {
		t.Fatalf("unexpected usage: %+v", turn.Usage)
	}
}
