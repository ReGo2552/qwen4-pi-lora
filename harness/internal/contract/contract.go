package contract

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// PiContract captures the exact OpenAI-compatible request/response contract sent by pi.
type PiContract struct {
	SchemaVersion   string           `json:"schema_version"`
	CapturedAt      time.Time        `json:"captured_at"`
	CaptureMode     string           `json:"capture_mode"`
	PiVersion       string           `json:"pi_version,omitempty"`
	Platform        string           `json:"platform,omitempty"`
	EndpointPath    string           `json:"endpoint_path"`
	Model           string           `json:"model"`
	Lora            string           `json:"lora,omitempty"`
	Stream          bool             `json:"stream"`
	ReasoningEffort string           `json:"reasoning_effort,omitempty"`
	SystemRole      string           `json:"system_role"`
	SystemPrompt    string           `json:"system_prompt"`
	ToolNames       []string         `json:"tool_names"`
	Tools           []ToolDefinition `json:"tools"`
	ExtraTopLevel   map[string]any   `json:"extra_top_level,omitempty"`
	ResponseShape   *ResponseShape   `json:"response_shape,omitempty"`
}

// ToolDefinition preserves the exact JSON schema sent in the tools[] array.
type ToolDefinition struct {
	Type     string          `json:"type"`
	Function ToolFunctionDef `json:"function"`
}

type ToolFunctionDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      *bool           `json:"strict,omitempty"`
}

// ResponseShape summarizes how the inference server (e.g. basalt) formats responses.
type ResponseShape struct {
	StatusCode      int      `json:"status_code"`
	ContentType     string   `json:"content_type"`
	ReasoningField  string   `json:"reasoning_field,omitempty"`
	HasToolCalls    bool     `json:"has_tool_calls"`
	LoraGeneration  string   `json:"x_lora_generation,omitempty"`
	FinishReasons   []string `json:"finish_reasons,omitempty"`
	SawUsageInChunk bool     `json:"saw_usage_in_chunk"`
}

// ChatCompletionRequest is a partial typed view of an OpenAI /v1/chat/completions payload.
type ChatCompletionRequest struct {
	Model           string           `json:"model"`
	Lora            string           `json:"lora,omitempty"`
	Stream          bool             `json:"stream"`
	ReasoningEffort string           `json:"reasoning_effort,omitempty"`
	Messages        []ChatMessage    `json:"messages"`
	Tools           []ToolDefinition `json:"tools"`
}

type ChatMessage struct {
	Role             string          `json:"role"`
	Content          json.RawMessage `json:"content,omitempty"`
	ReasoningContent string          `json:"reasoning_content,omitempty"`
	Reasoning        string          `json:"reasoning,omitempty"`
	ToolCalls        []ToolCall      `json:"tool_calls,omitempty"`
	ToolCallID       string          `json:"tool_call_id,omitempty"`
	Name             string          `json:"name,omitempty"`
}

type ToolCall struct {
	Index    int              `json:"index,omitempty"`
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// AssistantTurn is the reconstructed assistant response from either SSE or JSON.
type AssistantTurn struct {
	Content          string     `json:"content,omitempty"`
	ReasoningField   string     `json:"reasoning_field,omitempty"`
	ReasoningContent string     `json:"reasoning_content,omitempty"`
	ToolCalls        []ToolCall `json:"tool_calls,omitempty"`
	FinishReason     string     `json:"finish_reason,omitempty"`
	Usage            *Usage     `json:"usage,omitempty"`
}

// ExtractMessageText flattens string or multimodal content arrays into plain text.
func ExtractMessageText(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return s
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(trimmed, &parts); err == nil {
		var b strings.Builder
		for i, p := range parts {
			if i > 0 && p.Text != "" {
				b.WriteString("\n")
			}
			b.WriteString(p.Text)
		}
		return b.String()
	}
	return string(trimmed)
}

// ExtractContract builds a PiContract from a raw /v1/chat/completions request JSON payload.
func ExtractContract(reqBody []byte, endpointPath, mode, piVersion, platform string) (*PiContract, error) {
	var parsed ChatCompletionRequest
	if err := json.Unmarshal(reqBody, &parsed); err != nil {
		return nil, fmt.Errorf("parse chat completion request: %w", err)
	}

	var generic map[string]any
	if err := json.Unmarshal(reqBody, &generic); err != nil {
		return nil, fmt.Errorf("parse request top-level keys: %w", err)
	}

	knownKeys := map[string]bool{
		"model": true, "lora": true, "stream": true,
		"reasoning_effort": true, "messages": true, "tools": true,
	}
	extra := map[string]any{}
	for k, v := range generic {
		if !knownKeys[k] {
			extra[k] = v
		}
	}

	c := &PiContract{
		SchemaVersion:   "1.0",
		CapturedAt:      time.Now().UTC(),
		CaptureMode:     mode,
		PiVersion:       piVersion,
		Platform:        platform,
		EndpointPath:    endpointPath,
		Model:           parsed.Model,
		Lora:            parsed.Lora,
		Stream:          parsed.Stream,
		ReasoningEffort: parsed.ReasoningEffort,
		Tools:           parsed.Tools,
		ExtraTopLevel:   extra,
	}

	if len(parsed.Messages) > 0 && (parsed.Messages[0].Role == "system" || parsed.Messages[0].Role == "developer") {
		c.SystemRole = parsed.Messages[0].Role
		c.SystemPrompt = ExtractMessageText(parsed.Messages[0].Content)
	}

	c.ToolNames = make([]string, 0, len(parsed.Tools))
	for _, t := range parsed.Tools {
		c.ToolNames = append(c.ToolNames, t.Function.Name)
	}

	return c, nil
}

// ParseResponse reconstructs an AssistantTurn from either an SSE stream or a JSON completion body.
func ParseResponse(contentType string, body []byte) (*AssistantTurn, error) {
	if strings.Contains(strings.ToLower(contentType), "text/event-stream") || bytes.Contains(body, []byte("\ndata:")) || bytes.HasPrefix(bytes.TrimSpace(body), []byte("data:")) {
		return parseSSEResponse(body)
	}
	return parseJSONResponse(body)
}

func parseJSONResponse(body []byte) (*AssistantTurn, error) {
	var resp struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content          string     `json:"content"`
				ReasoningContent string     `json:"reasoning_content"`
				Reasoning        string     `json:"reasoning"`
				ToolCalls        []ToolCall `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage *Usage `json:"usage"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse JSON completion response: %w", err)
	}
	turn := &AssistantTurn{Usage: resp.Usage}
	if len(resp.Choices) > 0 {
		ch := resp.Choices[0]
		turn.Content = ch.Message.Content
		turn.FinishReason = ch.FinishReason
		turn.ToolCalls = ch.Message.ToolCalls
		if ch.Message.ReasoningContent != "" {
			turn.ReasoningField = "reasoning_content"
			turn.ReasoningContent = ch.Message.ReasoningContent
		} else if ch.Message.Reasoning != "" {
			turn.ReasoningField = "reasoning"
			turn.ReasoningContent = ch.Message.Reasoning
		}
	}
	return turn, nil
}

func parseSSEResponse(body []byte) (*AssistantTurn, error) {
	turn := &AssistantTurn{}
	var contentBuf strings.Builder
	var reasoningBuf strings.Builder
	toolCallsByIdx := map[int]*ToolCall{}
	maxIdx := -1

	scanner := bufio.NewScanner(bytes.NewReader(body))
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				FinishReason *string `json:"finish_reason"`
				Delta        struct {
					Content          string     `json:"content"`
					ReasoningContent string     `json:"reasoning_content"`
					Reasoning        string     `json:"reasoning"`
					ToolCalls        []ToolCall `json:"tool_calls"`
				} `json:"delta"`
			} `json:"choices"`
			Usage *Usage `json:"usage"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if chunk.Usage != nil {
			u := *chunk.Usage
			turn.Usage = &u
		}
		for _, ch := range chunk.Choices {
			if ch.FinishReason != nil && *ch.FinishReason != "" {
				turn.FinishReason = *ch.FinishReason
			}
			if ch.Delta.Content != "" {
				contentBuf.WriteString(ch.Delta.Content)
			}
			if ch.Delta.ReasoningContent != "" {
				turn.ReasoningField = "reasoning_content"
				reasoningBuf.WriteString(ch.Delta.ReasoningContent)
			}
			if ch.Delta.Reasoning != "" {
				if turn.ReasoningField == "" {
					turn.ReasoningField = "reasoning"
				}
				reasoningBuf.WriteString(ch.Delta.Reasoning)
			}
			for _, tc := range ch.Delta.ToolCalls {
				idx := tc.Index
				if idx > maxIdx {
					maxIdx = idx
				}
				existing, ok := toolCallsByIdx[idx]
				if !ok {
					cp := ToolCall{Index: idx, Type: "function"}
					toolCallsByIdx[idx] = &cp
					existing = &cp
				}
				if tc.ID != "" {
					existing.ID = tc.ID
				}
				if tc.Type != "" {
					existing.Type = tc.Type
				}
				if tc.Function.Name != "" {
					existing.Function.Name += tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					existing.Function.Arguments += tc.Function.Arguments
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan SSE response: %w", err)
	}

	turn.Content = contentBuf.String()
	turn.ReasoningContent = reasoningBuf.String()
	for i := 0; i <= maxIdx; i++ {
		if tc, ok := toolCallsByIdx[i]; ok {
			turn.ToolCalls = append(turn.ToolCalls, *tc)
		}
	}
	return turn, nil
}

// SaveContract writes pretty-printed JSON to disk.
func SaveContract(path string, c *PiContract) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// LoadContract reads a saved pi_contract.json file.
func LoadContract(path string) (*PiContract, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c PiContract
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
