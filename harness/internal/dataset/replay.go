package dataset

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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

var replayContainerSeq uint64

func nextReplayContainerName(prefix string) string {
	seq := atomic.AddUint64(&replayContainerSeq, 1)
	return fmt.Sprintf("%s-%d-%d-%d", prefix, os.Getpid(), seq, time.Now().UnixNano())
}

// ReplayOptions controls grounded execution of plan.json trajectories inside the sandbox.
type ReplayOptions struct {
	Mode           string // "docker" (default) or "local"
	DockerImage    string // default "qwen4-pi-sandbox:latest"
	ContractPath   string // default "contract/pi_contract.json"
	ReplayScript   string // default "sandbox/replay_plan.mjs"
	CheckFailStart bool   // verify starter workspace FAILS verify.sh before replaying plan.json
	TimeoutSec     int    // per-phase timeout (default 120)
}

// ReplayResult reports the outcome of replaying one task's plan.json.
type ReplayResult struct {
	TaskID           string             `json:"task_id"`
	Category         string             `json:"category"`
	HasPlan          bool               `json:"has_plan"`
	StartFailedAsExp bool               `json:"start_failed_as_expected"`
	ReplayOK         bool               `json:"replay_ok"`
	VerifyPassed     bool               `json:"verify_passed"`
	ContractValid    bool               `json:"contract_valid"`
	Record           *trajectory.Record `json:"-"`
	Error            string             `json:"error,omitempty"`
	DurationMs       int64              `json:"duration_ms"`
}

// ReplayTask executes tasks/train/<id>/plan.json using real pi 1.9.0 tools and verifies with verify/verify.sh.
func ReplayTask(ctx context.Context, spec *task.Spec, piContract *contract.PiContract, opts ReplayOptions) (res ReplayResult) {
	start := time.Now()
	if opts.Mode == "" {
		opts.Mode = "docker"
	}
	if opts.DockerImage == "" {
		opts.DockerImage = "qwen4-pi-sandbox:latest"
	}
	if opts.ReplayScript == "" {
		opts.ReplayScript = "sandbox/replay_plan.mjs"
	}
	if opts.TimeoutSec <= 0 {
		opts.TimeoutSec = 120
	}

	res = ReplayResult{
		TaskID:   spec.ID,
		Category: spec.Category,
	}
	defer func() {
		res.DurationMs = time.Since(start).Milliseconds()
	}()

	planPath := filepath.Join(spec.Dir, "plan.json")
	if st, err := os.Stat(planPath); err != nil || st.IsDir() {
		res.Error = "missing plan.json"
		return res
	}
	res.HasPlan = true

	tmpRoot, err := os.MkdirTemp("", "pi-replay-*")
	if err != nil {
		res.Error = fmt.Sprintf("mkdirtemp: %v", err)
		return res
	}
	defer os.RemoveAll(tmpRoot)

	// Optional sanity gate: verify starter workspace FAILS verify.sh.
	if opts.CheckFailStart {
		startWS := filepath.Join(tmpRoot, "start_ws")
		if err := copyDir(spec.WorkspaceDir, startWS); err != nil {
			res.Error = fmt.Sprintf("copy start workspace: %v", err)
			return res
		}
		vCtx, vCancel := context.WithTimeout(ctx, time.Duration(opts.TimeoutSec)*time.Second)
		vOut, vCode, _ := runVerify(vCtx, spec.VerifyDir, startWS, opts)
		vCancel()
		if vCode == 0 {
			res.Error = "starter workspace unexpectedly PASSED verify.sh (task is already solved)"
			return res
		}
		_ = vOut
		res.StartFailedAsExp = true
	}

	// Copy fresh starter workspace for replay.
	wsDir := filepath.Join(tmpRoot, "workspace")
	if err := copyDir(spec.WorkspaceDir, wsDir); err != nil {
		res.Error = fmt.Sprintf("copy replay workspace: %v", err)
		return res
	}
	outDir := filepath.Join(tmpRoot, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		res.Error = fmt.Sprintf("mkdir out: %v", err)
		return res
	}

	// Phase 1: Execute plan.json through real read/write/edit/bash tools.
	rCtx, rCancel := context.WithTimeout(ctx, time.Duration(opts.TimeoutSec)*time.Second)
	rOut, rCode, rErr := runReplay(rCtx, spec, planPath, wsDir, outDir, opts)
	rCancel()
	if rErr != nil || rCode != 0 {
		res.Error = fmt.Sprintf("replay failed (exit=%d): %s", rCode, trimStr(string(rOut), 600))
		return res
	}
	res.ReplayOK = true

	// Phase 2: Verify resulting workspace with hidden verify/verify.sh (--network=none).
	vCtx, vCancel := context.WithTimeout(ctx, time.Duration(opts.TimeoutSec)*time.Second)
	vOut, vCode, vErr := runVerify(vCtx, spec.VerifyDir, wsDir, opts)
	vCancel()
	if vErr != nil || vCode != 0 {
		res.Error = fmt.Sprintf("verify.sh failed after replay (exit=%d): %s", vCode, trimStr(string(vOut), 600))
		return res
	}
	res.VerifyPassed = true

	// Load recorded trajectory, compute metrics, and validate against pi_contract.json.
	trajBytes, err := os.ReadFile(filepath.Join(outDir, "trajectory.json"))
	if err != nil {
		res.Error = fmt.Sprintf("read replayed trajectory.json: %v", err)
		return res
	}
	var rec trajectory.Record
	if err := json.Unmarshal(trajBytes, &rec); err != nil {
		res.Error = fmt.Sprintf("parse trajectory.json: %v", err)
		return res
	}
	rec.Passed = true
	m := trajectory.ComputeMetrics(rec.Messages, true)
	rec.Metrics = &m

	issues := trajectory.Validate(&rec, piContract)
	if len(issues) > 0 {
		res.Error = fmt.Sprintf("contract validation failed: %s", strings.Join(issues, "; "))
		return res
	}
	res.ContractValid = true
	res.Record = &rec
	return res
}

func runReplay(ctx context.Context, spec *task.Spec, planPath, wsDir, outDir string, opts ReplayOptions) ([]byte, int, error) {
	absWS, _ := filepath.Abs(wsDir)
	absOut, _ := filepath.Abs(outDir)
	absTask, _ := filepath.Abs(filepath.Join(spec.Dir, "task.json"))
	absPlan, _ := filepath.Abs(planPath)
	absContract, _ := filepath.Abs(opts.ContractPath)
	absScript, _ := filepath.Abs(opts.ReplayScript)

	if opts.Mode == "local" {
		cmd := exec.CommandContext(ctx, "node", absScript,
			"--workspace", absWS,
			"--task", absTask,
			"--plan", absPlan,
			"--contract", absContract,
			"--out", filepath.Join(absOut, "trajectory.json"),
		)
		out, err := cmd.CombinedOutput()
		return out, exitCode(err), err
	}

	cname := nextReplayContainerName("qwen4-replay")
	args := []string{
		"run", "--rm",
		"--name", cname,
		"--network=none",
		"-v", absWS + ":/workspace",
		"-v", absOut + ":/out",
		"-v", absTask + ":/tmp/task.json:ro",
		"-v", absPlan + ":/tmp/plan.json:ro",
		"-v", absContract + ":/tmp/pi_contract.json:ro",
		"-v", absScript + ":/tmp/replay_plan.mjs:ro",
		opts.DockerImage,
		"node", "/tmp/replay_plan.mjs",
		"--workspace", "/workspace",
		"--task", "/tmp/task.json",
		"--plan", "/tmp/plan.json",
		"--contract", "/tmp/pi_contract.json",
		"--out", "/out/trajectory.json",
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		_ = exec.Command("docker", "rm", "-f", cname).Run()
	}
	return out, exitCode(err), err
}

func runVerify(ctx context.Context, verifyDir, wsDir string, opts ReplayOptions) ([]byte, int, error) {
	absWS, _ := filepath.Abs(wsDir)
	absVerify, _ := filepath.Abs(verifyDir)

	if opts.Mode == "local" {
		bashBin := "bash"
		script := filepath.Join(absVerify, "verify.sh")
		vEnv := absVerify
		wEnv := absWS
		if runtime.GOOS == "windows" {
			for _, c := range []string{`C:\Program Files\Git\bin\bash.exe`, `C:\Program Files\Git\usr\bin\bash.exe`} {
				if st, err := os.Stat(c); err == nil && !st.IsDir() {
					bashBin = c
					break
				}
			}
			script = filepath.ToSlash(script)
			vEnv = filepath.ToSlash(vEnv)
			wEnv = filepath.ToSlash(wEnv)
		}
		cmd := exec.CommandContext(ctx, bashBin, script)
		cmd.Dir = absWS
		cmd.Env = append(os.Environ(), "VERIFY_DIR="+vEnv, "WORKSPACE_DIR="+wEnv)
		out, err := cmd.CombinedOutput()
		return out, exitCode(err), err
	}

	cname := nextReplayContainerName("qwen4-rverify")
	args := []string{
		"run", "--rm",
		"--name", cname,
		"--network=none",
		"-v", absWS + ":/workspace",
		"-v", absVerify + ":/verify:ro",
		opts.DockerImage,
		"bash", "/verify/verify.sh",
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		_ = exec.Command("docker", "rm", "-f", cname).Run()
	}
	return out, exitCode(err), err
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

func trimStr(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return "...(truncated)...\n" + s[len(s)-max:]
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(p, target)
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
