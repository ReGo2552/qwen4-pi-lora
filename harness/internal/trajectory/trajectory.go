package trajectory

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"qwen4-pi-lora/harness/internal/contract"
)

// Record is the canonical JSONL format for collected SFT/DAgger/eval trajectories.
type Record struct {
	TaskID   string                 `json:"task_id"`
	Category string                 `json:"category"`
	Source   string                 `json:"source"`
	Model    string                 `json:"model"`
	Lora     string                 `json:"lora,omitempty"`
	Passed   bool                   `json:"passed"`
	Messages []contract.ChatMessage `json:"messages"`
	Metrics  *Metrics               `json:"metrics,omitempty"`
}

// Metrics summarizes tool discipline and verbosity over a trajectory.
type Metrics struct {
	AssistantTurns    int            `json:"assistant_turns"`
	ToolCallsTotal    int            `json:"tool_calls_total"`
	ToolCallsByName   map[string]int `json:"tool_calls_by_name"`
	EditCalls         int            `json:"edit_calls"`
	EditErrors        int            `json:"edit_errors"`
	EditFirstTryRate  float64        `json:"edit_first_try_rate"`
	ToolErrorsTotal   int            `json:"tool_errors_total"`
	HasRecovery       bool           `json:"has_recovery"`
	BlindWrite        bool           `json:"blind_write"`
	CJKChars          int            `json:"cjk_chars"`
	AssistantChars    int            `json:"assistant_chars"`
	ReasoningChars    int            `json:"reasoning_chars"`
	ToolOutputChars   int            `json:"tool_output_chars"`
}

// ComputeMetrics inspects a message list and calculates agent discipline metrics.
func ComputeMetrics(messages []contract.ChatMessage, passed bool) Metrics {
	m := Metrics{
		ToolCallsByName: map[string]int{},
	}
	toolNameByID := map[string]string{}
	inspectedBeforeModify := false
	seenModify := false

	for _, msg := range messages {
		switch msg.Role {
		case "assistant":
			m.AssistantTurns++
			contentText := contract.ExtractMessageText(msg.Content)
			m.AssistantChars += len(contentText)
			m.CJKChars += countCJK(contentText)
			if msg.ReasoningContent != "" {
				m.ReasoningChars += len(msg.ReasoningContent)
				m.CJKChars += countCJK(msg.ReasoningContent)
			} else if msg.Reasoning != "" {
				m.ReasoningChars += len(msg.Reasoning)
				m.CJKChars += countCJK(msg.Reasoning)
			}
			for _, tc := range msg.ToolCalls {
				m.ToolCallsTotal++
				m.ToolCallsByName[tc.Function.Name]++
				if tc.ID != "" {
					toolNameByID[tc.ID] = tc.Function.Name
				}
				switch tc.Function.Name {
				case "read", "bash":
					if !seenModify {
						inspectedBeforeModify = true
					}
				case "write", "edit":
					if !seenModify && !inspectedBeforeModify {
						m.BlindWrite = true
					}
					seenModify = true
				}
				if tc.Function.Name == "edit" {
					m.EditCalls++
				}
			}
		case "tool":
			text := contract.ExtractMessageText(msg.Content)
			m.ToolOutputChars += len(text)
			if looksLikeToolError(text) {
				m.ToolErrorsTotal++
				name := msg.Name
				if name == "" {
					name = toolNameByID[msg.ToolCallID]
				}
				if name == "edit" {
					m.EditErrors++
				}
			}
		}
	}

	if m.EditCalls > 0 {
		okEdits := m.EditCalls - m.EditErrors
		if okEdits < 0 {
			okEdits = 0
		}
		m.EditFirstTryRate = float64(okEdits) / float64(m.EditCalls)
	}
	m.HasRecovery = passed && m.ToolErrorsTotal > 0
	return m
}

func countCJK(s string) int {
	n := 0
	for _, r := range s {
		if (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) {
			n++
		}
	}
	return n
}

func looksLikeToolError(output string) bool {
	lower := strings.ToLower(strings.TrimSpace(output))
	if lower == "" {
		return false
	}
	errorMarkers := []string{
		"error:",
		"could not find",
		"not found in",
		"no match found",
		"found multiple",
		"exit code ",
		"command exited with",
		"fail\t",
		"--- fail:",
		"syntaxerror:",
	}
	for _, marker := range errorMarkers {
		if strings.Contains(lower, marker) {
			if marker == "exit code " && strings.Contains(lower, "exit code 0") {
				continue
			}
			return true
		}
	}
	return false
}

// Validate checks structural integrity and optional alignment with pi_contract.json.
func Validate(rec *Record, piContract *contract.PiContract) []string {
	var issues []string
	if strings.TrimSpace(rec.TaskID) == "" {
		issues = append(issues, "missing task_id")
	}
	if len(rec.Messages) < 3 {
		issues = append(issues, fmt.Sprintf("too few messages (%d)", len(rec.Messages)))
		return issues
	}
	if rec.Messages[0].Role != "system" && rec.Messages[0].Role != "developer" {
		issues = append(issues, fmt.Sprintf("messages[0].role=%q (expected system)", rec.Messages[0].Role))
	}

	allowedTools := map[string]bool{}
	requiredParams := map[string][]string{}
	if piContract != nil {
		for _, t := range piContract.Tools {
			allowedTools[t.Function.Name] = true
			var schema struct {
				Required []string `json:"required"`
			}
			if len(t.Function.Parameters) > 0 && json.Unmarshal(t.Function.Parameters, &schema) == nil {
				requiredParams[t.Function.Name] = schema.Required
			}
		}
		for _, name := range piContract.ToolNames {
			allowedTools[name] = true
		}
	}

	pendingToolCalls := map[string]bool{}
	assistantCount := 0
	for i, msg := range rec.Messages {
		switch msg.Role {
		case "assistant":
			assistantCount++
			text := strings.TrimSpace(contract.ExtractMessageText(msg.Content))
			if text == "" && len(msg.ToolCalls) == 0 {
				issues = append(issues, fmt.Sprintf("messages[%d]: empty assistant turn", i))
			}
			for _, tc := range msg.ToolCalls {
				if tc.Function.Name == "" {
					issues = append(issues, fmt.Sprintf("messages[%d]: tool_call missing function.name", i))
				} else if len(allowedTools) > 0 && !allowedTools[tc.Function.Name] {
					issues = append(issues, fmt.Sprintf("messages[%d]: tool %q not in pi_contract.json %v", i, tc.Function.Name, piContract.ToolNames))
				}
				var argMap map[string]any
				if err := json.Unmarshal([]byte(tc.Function.Arguments), &argMap); err != nil {
					issues = append(issues, fmt.Sprintf("messages[%d]: invalid JSON object arguments for %q: %v", i, tc.Function.Name, err))
				} else if reqKeys := requiredParams[tc.Function.Name]; len(reqKeys) > 0 {
					for _, rk := range reqKeys {
						if _, ok := argMap[rk]; !ok {
							issues = append(issues, fmt.Sprintf("messages[%d]: tool %q missing required argument %q", i, tc.Function.Name, rk))
						}
					}
				}
				if tc.ID != "" {
					pendingToolCalls[tc.ID] = true
				}
			}
		case "tool":
			if msg.ToolCallID == "" {
				issues = append(issues, fmt.Sprintf("messages[%d]: tool message missing tool_call_id", i))
			} else if !pendingToolCalls[msg.ToolCallID] {
				issues = append(issues, fmt.Sprintf("messages[%d]: orphan tool_call_id %q", i, msg.ToolCallID))
			} else {
				delete(pendingToolCalls, msg.ToolCallID)
			}
		}
	}
	if assistantCount == 0 {
		issues = append(issues, "no assistant messages")
	}
	for id := range pendingToolCalls {
		issues = append(issues, fmt.Sprintf("unanswered tool_call_id %q", id))
	}
	return issues
}

// ValidateJSONLFile validates every record in a JSONL file and returns summary stats + errors.
type FileValidationReport struct {
	TotalRecords   int
	ValidRecords   int
	InvalidRecords int
	PassedRecords  int
	RecoveryCount  int
	Errors         []string
}

func ValidateJSONLFile(path string, piContract *contract.PiContract) (*FileValidationReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	rep := &FileValidationReport{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 32*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		rep.TotalRecords++
		var rec Record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			rep.InvalidRecords++
			rep.Errors = append(rep.Errors, fmt.Sprintf("line %d: json parse error: %v", lineNo, err))
			continue
		}
		issues := Validate(&rec, piContract)
		if len(issues) > 0 {
			rep.InvalidRecords++
			rep.Errors = append(rep.Errors, fmt.Sprintf("line %d (%s): %s", lineNo, rec.TaskID, strings.Join(issues, "; ")))
			continue
		}
		rep.ValidRecords++
		if rec.Passed {
			rep.PassedRecords++
		}
		m := ComputeMetrics(rec.Messages, rec.Passed)
		if m.HasRecovery {
			rep.RecoveryCount++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rep, nil
}
