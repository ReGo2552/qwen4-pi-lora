package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"qwen4-pi-lora/harness/internal/contract"
	"qwen4-pi-lora/harness/internal/task"
	"qwen4-pi-lora/harness/internal/trajectory"
)

var evalContainerSeq uint64

func nextEvalContainerName(prefix string) string {
	seq := atomic.AddUint64(&evalContainerSeq, 1)
	return fmt.Sprintf("%s-%d-%d-%d", prefix, os.Getpid(), seq, time.Now().UnixNano())
}

// Options configures a benchmark / eval run.
type Options struct {
	Mode         string // "docker" (default) or "local"
	DockerImage  string // e.g. "qwen4-pi-sandbox:latest"
	UpstreamURL  string // e.g. "http://127.0.0.1:8080"
	Model        string // e.g. "qwen4-35b-a3b-nvfp4"
	Lora         string // optional basalt runtime LoRA name
	Thinking     string // optional pi --thinking level
	Tools        string // default "read,bash,edit,write"
	RunDir       string // output directory for run artifacts
	VerifyOnly   bool   // skip agent, only run verify.sh on initial workspace (sanity check)
	KeepWorkdirs bool   // preserve copied workspace directories after verification
}

// TaskResult records the full outcome and metrics for one task.
type TaskResult struct {
	TaskID           string               `json:"task_id"`
	Category         string               `json:"category"`
	Difficulty       string               `json:"difficulty"`
	Model            string               `json:"model"`
	Lora             string               `json:"lora,omitempty"`
	LoraGeneration   string               `json:"x_lora_generation,omitempty"`
	Mode             string               `json:"mode"`
	VerifyOnly       bool                 `json:"verify_only,omitempty"`
	Passed           bool                 `json:"passed"`
	AgentExitCode    int                  `json:"agent_exit_code"`
	VerifyExitCode   int                  `json:"verify_exit_code"`
	AgentDurationMs  int64                `json:"agent_duration_ms"`
	VerifyDurationMs int64                `json:"verify_duration_ms"`
	Turns            int                  `json:"turns"`
	PromptTokens     int                  `json:"prompt_tokens"`
	CompletionTokens int                  `json:"completion_tokens"`
	Metrics          *trajectory.Metrics  `json:"metrics,omitempty"`
	VerifyOutput     string               `json:"verify_output,omitempty"`
	Error            string               `json:"error,omitempty"`
}

// Summary aggregates metrics across all tasks in a run.
type Summary struct {
	TotalTasks          int                        `json:"total_tasks"`
	PassedTasks         int                        `json:"passed_tasks"`
	PassRate            float64                    `json:"pass_rate"`
	AvgTurns            float64                    `json:"avg_turns"`
	AvgCompletionTokens float64                    `json:"avg_completion_tokens"`
	AvgReasoningChars   float64                    `json:"avg_reasoning_chars"`
	EditCallsTotal      int                        `json:"edit_calls_total"`
	EditErrorsTotal     int                        `json:"edit_errors_total"`
	EditFirstTryRate    float64                    `json:"edit_first_try_rate"`
	WriteCallsTotal     int                        `json:"write_calls_total"`
	BlindWriteTasks     int                        `json:"blind_write_tasks"`
	CJKAffectedTasks    int                        `json:"cjk_affected_tasks"`
	CJKCharsTotal       int                        `json:"cjk_chars_total"`
	ByCategory          map[string]CategorySummary `json:"by_category"`
}

type CategorySummary struct {
	Total    int     `json:"total"`
	Passed   int     `json:"passed"`
	PassRate float64 `json:"pass_rate"`
}

// RunTask executes one task (agent solve + hidden verification) and persists logs under opts.RunDir.
func RunTask(ctx context.Context, spec *task.Spec, opts Options) TaskResult {
	if opts.Mode == "" {
		opts.Mode = "docker"
	}
	if opts.DockerImage == "" {
		opts.DockerImage = "qwen4-pi-sandbox:latest"
	}
	if opts.Tools == "" {
		opts.Tools = "read,bash,edit,write"
	}

	res := TaskResult{
		TaskID:     spec.ID,
		Category:   spec.Category,
		Difficulty: spec.Difficulty,
		Model:      opts.Model,
		Lora:       opts.Lora,
		Mode:       opts.Mode,
		VerifyOnly: opts.VerifyOnly,
	}

	taskOutDir := filepath.Join(opts.RunDir, spec.ID)
	workDir := filepath.Join(taskOutDir, "workspace")
	if err := os.MkdirAll(taskOutDir, 0o755); err != nil {
		res.Error = fmt.Sprintf("mkdir taskOutDir: %v", err)
		return res
	}
	if err := copyDir(spec.WorkspaceDir, workDir); err != nil {
		res.Error = fmt.Sprintf("copy workspace: %v", err)
		return res
	}
	if !opts.KeepWorkdirs {
		defer os.RemoveAll(workDir)
	}

	var recordedTurns []contract.TurnRecord
	if !opts.VerifyOnly {
		listenAddr := "127.0.0.1:0"
		if opts.Mode == "docker" {
			listenAddr = "0.0.0.0:0"
		}
		proxy, err := contract.NewRecordingProxy(contract.ProxyOptions{
			ListenAddr:  listenAddr,
			UpstreamURL: opts.UpstreamURL,
			ForceLora:   opts.Lora,
			StoreRawReq: true,
		})
		if err != nil {
			res.Error = fmt.Sprintf("init proxy: %v", err)
			return res
		}
		boundAddr, err := proxy.Start()
		if err != nil {
			res.Error = fmt.Sprintf("start proxy: %v", err)
			return res
		}
		_, port, _ := net.SplitHostPort(boundAddr)

		agentTimeout := time.Duration(spec.TimeoutSec) * time.Second
		if agentTimeout <= 0 {
			agentTimeout = 180 * time.Second
		}
		agentCtx, cancel := context.WithTimeout(ctx, agentTimeout)
		agentStart := time.Now()

		var agentOut []byte
		var agentErr error
		if opts.Mode == "docker" {
			agentOut, res.AgentExitCode, agentErr = runAgentDocker(agentCtx, spec, workDir, taskOutDir, port, opts)
		} else {
			agentOut, res.AgentExitCode, agentErr = runAgentLocal(agentCtx, spec, workDir, taskOutDir, port, opts)
		}
		cancel()

		res.AgentDurationMs = time.Since(agentStart).Milliseconds()
		_ = os.WriteFile(filepath.Join(taskOutDir, "pi_output.log"), agentOut, 0o644)

		shutCtx, shutCancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = proxy.Shutdown(shutCtx)
		shutCancel()

		recordedTurns = proxy.Turns()
		_ = writeTurnsJSONL(filepath.Join(taskOutDir, "turns.jsonl"), recordedTurns)
		if agentErr != nil && res.AgentExitCode == 0 {
			res.AgentExitCode = -1
			res.Error = fmt.Sprintf("agent run: %v", agentErr)
		}
	}

	// Verification phase: mount verify/ ONLY now (offline in Docker).
	verifyCtx, verifyCancel := context.WithTimeout(ctx, 120*time.Second)
	defer verifyCancel()
	verifyStart := time.Now()
	var verifyOut []byte
	var verifyErr error
	if opts.Mode == "docker" {
		verifyOut, res.VerifyExitCode, verifyErr = runVerifyDocker(verifyCtx, spec.VerifyDir, workDir, opts.DockerImage)
	} else {
		verifyOut, res.VerifyExitCode, verifyErr = runVerifyLocal(verifyCtx, spec.VerifyDir, workDir)
	}
	res.VerifyDurationMs = time.Since(verifyStart).Milliseconds()
	_ = os.WriteFile(filepath.Join(taskOutDir, "verify.log"), verifyOut, 0o644)
	res.VerifyOutput = trimOutput(string(verifyOut), 4000)

	if verifyErr == nil && res.VerifyExitCode == 0 {
		res.Passed = true
	} else if verifyErr != nil && res.Error == "" {
		res.Error = fmt.Sprintf("verify: %v", verifyErr)
	}

	// Aggregate turn/token metrics from recorded HTTP turns.
	if len(recordedTurns) > 0 {
		res.Turns = len(recordedTurns)
		for _, t := range recordedTurns {
			if t.LoraGeneration != "" {
				res.LoraGeneration = t.LoraGeneration
			}
			if t.Assistant != nil && t.Assistant.Usage != nil {
				res.PromptTokens += t.Assistant.Usage.PromptTokens
				res.CompletionTokens += t.Assistant.Usage.CompletionTokens
			}
		}
		// Reconstruct final conversation messages from the last request + last assistant turn.
		if msgs := reconstructMessages(recordedTurns); len(msgs) > 0 {
			m := trajectory.ComputeMetrics(msgs, res.Passed)
			res.Metrics = &m
			rec := trajectory.Record{
				TaskID:   spec.ID,
				Category: spec.Category,
				Source:   "eval",
				Model:    opts.Model,
				Lora:     opts.Lora,
				Passed:   res.Passed,
				Messages: msgs,
				Metrics:  &m,
			}
			if b, err := json.Marshal(rec); err == nil {
				_ = os.WriteFile(filepath.Join(taskOutDir, "trajectory.json"), append(b, '\n'), 0o644)
			}
		}
	}

	return res
}

func runAgentDocker(ctx context.Context, spec *task.Spec, workDir, taskOutDir, proxyPort string, opts Options) ([]byte, int, error) {
	absWork, _ := filepath.Abs(workDir)
	promptFile := filepath.Join(taskOutDir, "prompt.txt")
	if err := os.WriteFile(promptFile, []byte(spec.Prompt), 0o644); err != nil {
		return nil, -1, err
	}
	absPrompt, _ := filepath.Abs(promptFile)

	cname := nextEvalContainerName("qwen4-agent")
	args := []string{
		"run", "--rm",
		"--name", cname,
		"--add-host=host.docker.internal:host-gateway",
		"-v", absWork + ":/workspace",
		"-v", absPrompt + ":/tmp/prompt.txt:ro",
		"-e", "PI_BASE_URL=http://host.docker.internal:" + proxyPort + "/v1",
		"-e", "PI_MODEL=" + opts.Model,
		"-e", "PI_TOOLS=" + opts.Tools,
		"-e", "PI_PROMPT_FILE=/tmp/prompt.txt",
	}
	if opts.Thinking != "" {
		args = append(args, "-e", "PI_THINKING="+opts.Thinking)
	}
	args = append(args, opts.DockerImage, "/opt/sandbox/run_pi_in_sandbox.sh")

	cmd := exec.CommandContext(ctx, "docker", args...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		_ = exec.Command("docker", "rm", "-f", cname).Run()
	}
	return out, exitCode(err), err
}

func runVerifyDocker(ctx context.Context, verifyDir, workDir, image string) ([]byte, int, error) {
	absWork, _ := filepath.Abs(workDir)
	absVerify, _ := filepath.Abs(verifyDir)
	cname := nextEvalContainerName("qwen4-verify")
	args := []string{
		"run", "--rm",
		"--name", cname,
		"--network=none",
		"-v", absWork + ":/workspace",
		"-v", absVerify + ":/verify:ro",
		image,
		"bash", "/verify/verify.sh",
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		_ = exec.Command("docker", "rm", "-f", cname).Run()
	}
	return out, exitCode(err), err
}

func runAgentLocal(ctx context.Context, spec *task.Spec, workDir, taskOutDir, proxyPort string, opts Options) ([]byte, int, error) {
	agentDir := filepath.Join(taskOutDir, "pi-agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		return nil, -1, err
	}
	modelsJSON := fmt.Sprintf(`{
  "providers": {
    "evalproxy": {
      "baseUrl": "http://127.0.0.1:%s/v1",
      "api": "openai-completions",
      "apiKey": "eval-local",
      "models": [
        {
          "id": %q,
          "name": %q,
          "reasoning": true,
          "contextWindow": 262144,
          "maxTokens": 16384,
          "compat": {
            "supportsDeveloperRole": false,
            "supportsReasoningEffort": true
          }
        }
      ]
    }
  }
}
`, proxyPort, opts.Model, opts.Model)
	if err := os.WriteFile(filepath.Join(agentDir, "models.json"), []byte(modelsJSON), 0o644); err != nil {
		return nil, -1, err
	}

	args := []string{
		"--agent-dir", agentDir,
		"--provider", "evalproxy",
		"--model", opts.Model,
		"--tools", opts.Tools,
		"--no-skills",
		"--no-extensions",
		"--no-mcp",
		"--no-prompt-templates",
		"--no-themes",
		"--no-context-files",
		"--no-approve",
		"--no-session",
		"--offline",
		"--mode", "json",
		"-p",
	}
	if opts.Thinking != "" {
		args = append(args, "--thinking", opts.Thinking)
	}
	args = append(args, "--", spec.Prompt)

	cmd := exec.CommandContext(ctx, "pi", args...)
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()
	return out, exitCode(err), err
}

func runVerifyLocal(ctx context.Context, verifyDir, workDir string) ([]byte, int, error) {
	absVerify, _ := filepath.Abs(verifyDir)
	absWork, _ := filepath.Abs(workDir)
	script := filepath.Join(absVerify, "verify.sh")
	bashBin := findLocalBash()
	if runtime.GOOS == "windows" {
		absVerify = filepath.ToSlash(absVerify)
		absWork = filepath.ToSlash(absWork)
		script = filepath.ToSlash(script)
	}
	cmd := exec.CommandContext(ctx, bashBin, script)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(),
		"VERIFY_DIR="+absVerify,
		"WORKSPACE_DIR="+absWork,
	)
	out, err := cmd.CombinedOutput()
	return out, exitCode(err), err
}

func findLocalBash() string {
	if runtime.GOOS == "windows" {
		candidates := []string{
			`C:\Program Files\Git\bin\bash.exe`,
			`C:\Program Files\Git\usr\bin\bash.exe`,
		}
		for _, c := range candidates {
			if st, err := os.Stat(c); err == nil && !st.IsDir() {
				return c
			}
		}
	}
	return "bash"
}

func reconstructMessages(turns []contract.TurnRecord) []contract.ChatMessage {
	if len(turns) == 0 {
		return nil
	}
	last := turns[len(turns)-1]
	if len(last.RequestRaw) == 0 {
		return nil
	}
	var req contract.ChatCompletionRequest
	if err := json.Unmarshal(last.RequestRaw, &req); err != nil {
		return nil
	}
	msgs := req.Messages
	// Re-attach per-turn reasoning_content stripped by clients on subsequent turns.
	assistantIdx := 0
	for i := range msgs {
		if msgs[i].Role != "assistant" {
			continue
		}
		if assistantIdx < len(turns)-1 && turns[assistantIdx].Assistant != nil {
			if msgs[i].ReasoningContent == "" && turns[assistantIdx].Assistant.ReasoningContent != "" {
				msgs[i].ReasoningContent = turns[assistantIdx].Assistant.ReasoningContent
			}
		}
		assistantIdx++
	}
	if last.Assistant != nil {
		contentRaw, _ := json.Marshal(last.Assistant.Content)
		msgs = append(msgs, contract.ChatMessage{
			Role:             "assistant",
			Content:          contentRaw,
			ReasoningContent: last.Assistant.ReasoningContent,
			ToolCalls:        last.Assistant.ToolCalls,
		})
	}
	return msgs
}

// Summarize aggregates a slice of TaskResults into eval metrics.
func Summarize(results []TaskResult) Summary {
	s := Summary{
		TotalTasks: len(results),
		ByCategory: map[string]CategorySummary{},
	}
	if len(results) == 0 {
		return s
	}

	var totalTurns, totalCompTokens, totalReasoning int
	for _, r := range results {
		cat := s.ByCategory[r.Category]
		cat.Total++
		if r.Passed {
			s.PassedTasks++
			cat.Passed++
		}
		s.ByCategory[r.Category] = cat

		totalTurns += r.Turns
		totalCompTokens += r.CompletionTokens
		if r.Metrics != nil {
			totalReasoning += r.Metrics.ReasoningChars
			s.EditCallsTotal += r.Metrics.EditCalls
			s.EditErrorsTotal += r.Metrics.EditErrors
			s.WriteCallsTotal += r.Metrics.ToolCallsByName["write"]
			if r.Metrics.BlindWrite {
				s.BlindWriteTasks++
			}
			if r.Metrics.CJKChars > 0 {
				s.CJKAffectedTasks++
				s.CJKCharsTotal += r.Metrics.CJKChars
			}
		}
	}

	s.PassRate = float64(s.PassedTasks) / float64(s.TotalTasks)
	s.AvgTurns = float64(totalTurns) / float64(s.TotalTasks)
	s.AvgCompletionTokens = float64(totalCompTokens) / float64(s.TotalTasks)
	s.AvgReasoningChars = float64(totalReasoning) / float64(s.TotalTasks)
	if s.EditCallsTotal > 0 {
		s.EditFirstTryRate = float64(s.EditCallsTotal-s.EditErrorsTotal) / float64(s.EditCallsTotal)
	}
	for k, cat := range s.ByCategory {
		if cat.Total > 0 {
			cat.PassRate = float64(cat.Passed) / float64(cat.Total)
		}
		s.ByCategory[k] = cat
	}
	return s
}

func writeTurnsJSONL(path string, turns []contract.TurnRecord) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, t := range turns {
		if err := enc.Encode(t); err != nil {
			return err
		}
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	return -1
}

func trimOutput(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return "...(truncated)...\n" + s[len(s)-max:]
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
