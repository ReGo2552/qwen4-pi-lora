package dataset

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"qwen4-pi-lora/harness/internal/contract"
	"qwen4-pi-lora/harness/internal/task"
	"qwen4-pi-lora/harness/internal/trajectory"
)

// CurateOptions defines quality gates for converting raw verified trajectories into Qwen4 SFT JSONL.
type CurateOptions struct {
	MaxEstTokens         int     // drop trajectories above this estimated token budget (default 16384)
	MaxReasoningPerTurn  int     // drop if any single turn reasoning_content exceeds chars (default 2400)
	MaxAssistantTurns    int     // drop infinite/bloated loops (default 20)
	LeakJaccardThreshold float64 // reject train prompt if 5-gram Jaccard vs any eval prompt >= threshold (default 0.45)
	RequirePassed        bool    // default true
	RequireToolCall      bool    // drop 0-tool trajectories except category=="anchor"
	DisallowCJK          bool    // drop trajectories with CJK characters in assistant output/reasoning
	DisallowBlindWrite   bool    // drop trajectories that call write/edit before inspecting via read/bash
}

// SFTSample is the final training-ready JSONL row (compatible with apply_chat_template + assistant-only loss).
type SFTSample struct {
	ID          string                   `json:"id"`
	TaskID      string                   `json:"task_id"`
	Category    string                   `json:"category"`
	Source      string                   `json:"source"`
	HasRecovery bool                     `json:"has_recovery"`
	EstTokens   int                      `json:"est_tokens"`
	Tools       []contract.ToolDefinition `json:"tools"`
	Messages    []contract.ChatMessage   `json:"messages"`
	Metrics     trajectory.Metrics       `json:"metrics"`
}

// CurateStats summarizes kept vs dropped trajectories and dataset distribution.
type CurateStats struct {
	InputTotal           int            `json:"input_total"`
	KeptTotal            int            `json:"kept_total"`
	DroppedTotal         int            `json:"dropped_total"`
	DropReasons          map[string]int `json:"drop_reasons"`
	ByCategory           map[string]int `json:"by_category"`
	RecoveryCount        int            `json:"recovery_count"`
	RecoveryShare        float64        `json:"recovery_share"`
	EditCallsTotal       int            `json:"edit_calls_total"`
	EditErrorsTotal      int            `json:"edit_errors_total"`
	WriteCallsTotal      int            `json:"write_calls_total"`
	TokenBuckets         map[string]int `json:"token_buckets"`
	P50ReasoningChars    int            `json:"p50_reasoning_chars"`
	P95ReasoningChars    int            `json:"p95_reasoning_chars"`
	P50EstTokens         int            `json:"p50_est_tokens"`
	P95EstTokens         int            `json:"p95_est_tokens"`
}

// CurateFiles filters raw JSONL trajectories against pi_contract.json and tasks/eval/ leakage checks.
func CurateFiles(inputPaths []string, outPath string, piContract *contract.PiContract, evalTasks []*task.Spec, opts CurateOptions) (*CurateStats, error) {
	if opts.MaxEstTokens <= 0 {
		opts.MaxEstTokens = 16384
	}
	if opts.MaxReasoningPerTurn <= 0 {
		opts.MaxReasoningPerTurn = 2400
	}
	if opts.MaxAssistantTurns <= 0 {
		opts.MaxAssistantTurns = 20
	}
	if opts.LeakJaccardThreshold <= 0 {
		opts.LeakJaccardThreshold = 0.45
	}

	evalIDs := make(map[string]bool, len(evalTasks))
	evalShingles := make([]map[string]struct{}, 0, len(evalTasks))
	for _, et := range evalTasks {
		evalIDs[et.ID] = true
		evalShingles = append(evalShingles, wordShingles(et.Prompt, 5))
	}

	stats := &CurateStats{
		DropReasons:  map[string]int{},
		ByCategory:   map[string]int{},
		TokenBuckets: map[string]int{"<4k": 0, "4k-8k": 0, "8k-16k": 0, ">16k": 0},
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return nil, err
	}
	outFile, err := os.Create(outPath)
	if err != nil {
		return nil, err
	}
	defer outFile.Close()
	enc := json.NewEncoder(outFile)

	seenHashes := map[string]bool{}
	var allTurnReasoning []int
	var allEstTokens []int

	for _, inPath := range inputPaths {
		f, err := os.Open(inPath)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", inPath, err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 32*1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			stats.InputTotal++
			var rec trajectory.Record
			if err := json.Unmarshal([]byte(line), &rec); err != nil {
				stats.DroppedTotal++
				stats.DropReasons["json_parse_error"]++
				continue
			}

			if reason := checkRecord(&rec, piContract, evalIDs, evalShingles, seenHashes, opts); reason != "" {
				stats.DroppedTotal++
				stats.DropReasons[reason]++
				continue
			}

			m := trajectory.ComputeMetrics(rec.Messages, rec.Passed)
			estTok := estimateTokens(rec.Messages)
			if estTok > opts.MaxEstTokens {
				stats.DroppedTotal++
				stats.DropReasons["exceeds_max_tokens"]++
				continue
			}

			for _, msg := range rec.Messages {
				if msg.Role == "assistant" {
					rLen := len(msg.ReasoningContent)
					if rLen == 0 {
						rLen = len(msg.Reasoning)
					}
					if rLen > 0 {
						allTurnReasoning = append(allTurnReasoning, rLen)
					}
				}
			}

			sample := SFTSample{
				ID:          fmt.Sprintf("%s_%05d", rec.TaskID, stats.KeptTotal+1),
				TaskID:      rec.TaskID,
				Category:    rec.Category,
				Source:      rec.Source,
				HasRecovery: m.HasRecovery,
				EstTokens:   estTok,
				Tools:       piContract.Tools,
				Messages:    rec.Messages,
				Metrics:     m,
			}
			if err := enc.Encode(sample); err != nil {
				f.Close()
				return nil, err
			}

			stats.KeptTotal++
			stats.ByCategory[rec.Category]++
			if m.HasRecovery {
				stats.RecoveryCount++
			}
			stats.EditCallsTotal += m.EditCalls
			stats.EditErrorsTotal += m.EditErrors
			stats.WriteCallsTotal += m.ToolCallsByName["write"]
			allEstTokens = append(allEstTokens, estTok)

			switch {
			case estTok < 4096:
				stats.TokenBuckets["<4k"]++
			case estTok < 8192:
				stats.TokenBuckets["4k-8k"]++
			case estTok <= 16384:
				stats.TokenBuckets["8k-16k"]++
			default:
				stats.TokenBuckets[">16k"]++
			}
		}
		scanErr := sc.Err()
		f.Close()
		if scanErr != nil {
			return nil, fmt.Errorf("scan %s: %w", inPath, scanErr)
		}
	}

	if stats.KeptTotal > 0 {
		stats.RecoveryShare = float64(stats.RecoveryCount) / float64(stats.KeptTotal)
	}
	stats.P50ReasoningChars = percentile(allTurnReasoning, 50)
	stats.P95ReasoningChars = percentile(allTurnReasoning, 95)
	stats.P50EstTokens = percentile(allEstTokens, 50)
	stats.P95EstTokens = percentile(allEstTokens, 95)

	return stats, nil
}

func checkRecord(
	rec *trajectory.Record,
	piContract *contract.PiContract,
	evalIDs map[string]bool,
	evalShingles []map[string]struct{},
	seenHashes map[string]bool,
	opts CurateOptions,
) string {
	if opts.RequirePassed && !rec.Passed {
		return "not_passed"
	}
	if evalIDs[rec.TaskID] {
		return "eval_id_leakage"
	}
	if issues := trajectory.Validate(rec, piContract); len(issues) > 0 {
		return "contract_invalid"
	}

	// Check user prompt similarity against all eval tasks.
	userPrompt := firstUserPrompt(rec.Messages)
	if userPrompt != "" {
		sh := wordShingles(userPrompt, 5)
		if len(sh) >= 5 {
			for _, esh := range evalShingles {
				if jaccard(sh, esh) >= opts.LeakJaccardThreshold {
					return "eval_prompt_leakage"
				}
			}
		}
	}

	m := trajectory.ComputeMetrics(rec.Messages, rec.Passed)
	if m.AssistantTurns > opts.MaxAssistantTurns {
		return "too_many_turns"
	}
	if opts.RequireToolCall && rec.Category != "anchor" && m.ToolCallsTotal == 0 {
		return "no_tool_calls"
	}
	if opts.DisallowCJK && m.CJKChars > 0 {
		return "cjk_leakage"
	}
	if opts.DisallowBlindWrite && m.BlindWrite {
		return "blind_write"
	}
	for _, msg := range rec.Messages {
		if msg.Role == "assistant" {
			rLen := len(msg.ReasoningContent)
			if rLen == 0 {
				rLen = len(msg.Reasoning)
			}
			if rLen > opts.MaxReasoningPerTurn {
				return "bloated_reasoning"
			}
		}
	}

	// Deduplication by task_id + assistant content/tool calls fingerprint.
	h := trajectoryHash(rec)
	if seenHashes[h] {
		return "duplicate"
	}
	seenHashes[h] = true
	return ""
}

func firstUserPrompt(msgs []contract.ChatMessage) string {
	for _, m := range msgs {
		if m.Role == "user" {
			return contract.ExtractMessageText(m.Content)
		}
	}
	return ""
}

func estimateTokens(msgs []contract.ChatMessage) int {
	totalChars := 0
	for _, m := range msgs {
		totalChars += len(contract.ExtractMessageText(m.Content))
		totalChars += len(m.ReasoningContent) + len(m.Reasoning)
		for _, tc := range m.ToolCalls {
			totalChars += len(tc.Function.Name) + len(tc.Function.Arguments) + 24
		}
	}
	// Conservative approximation (~3.2 chars/token for mixed Russian + code).
	return int(float64(totalChars)/3.2) + len(msgs)*12
}

func trajectoryHash(rec *trajectory.Record) string {
	h := sha256.New()
	_, _ = h.Write([]byte(rec.TaskID))
	for _, m := range rec.Messages {
		if m.Role == "assistant" {
			_, _ = h.Write([]byte(contract.ExtractMessageText(m.Content)))
			for _, tc := range m.ToolCalls {
				_, _ = h.Write([]byte(tc.Function.Name))
				_, _ = h.Write([]byte(tc.Function.Arguments))
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func wordShingles(s string, k int) map[string]struct{} {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	out := make(map[string]struct{})
	if len(words) < k {
		return out
	}
	for i := 0; i <= len(words)-k; i++ {
		out[strings.Join(words[i:i+k], " ")] = struct{}{}
	}
	return out
}

func jaccard(a, b map[string]struct{}) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if _, ok := b[k]; ok {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func percentile(vals []int, pct int) int {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]int(nil), vals...)
	sort.Ints(cp)
	idx := (pct * (len(cp) - 1)) / 100
	return cp[idx]
}
