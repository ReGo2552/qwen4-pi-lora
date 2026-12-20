package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"qwen4-pi-lora/harness/internal/contract"
	"qwen4-pi-lora/harness/internal/dataset"
	"qwen4-pi-lora/harness/internal/task"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "replay":
		err = cmdReplay(os.Args[2:])
	case "curate":
		err = cmdCurate(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown subcommand: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`pi-dataset — Stage 2 trajectory replay executor and SFT dataset curator

Usage:
  pi-dataset replay -tasks tasks/train -out dataset/raw/train_replay.jsonl [-mode docker|local] [-workers 4] [-check-fail-start=true]
  pi-dataset curate -in dataset/raw/train_replay.jsonl -out dataset/curated/sft_v1.jsonl -eval-dir tasks/eval -contract contract/pi_contract.json`)
}

func cmdReplay(args []string) error {
	fs := flag.NewFlagSet("replay", flag.ExitOnError)
	tasksDir := fs.String("tasks", "tasks/train", "directory with training tasks containing plan.json")
	outPath := fs.String("out", "dataset/raw/train_replay.jsonl", "output JSONL file for grounded verified trajectories")
	contractPath := fs.String("contract", "contract/pi_contract.json", "path to pi_contract.json")
	replayScript := fs.String("replay-script", "sandbox/replay_plan.mjs", "path to replay_plan.mjs")
	mode := fs.String("mode", "docker", "execution mode: docker or local")
	image := fs.String("image", "qwen4-pi-sandbox:latest", "Docker image name")
	workers := fs.Int("workers", 4, "parallel replay workers")
	checkFailStart := fs.Bool("check-fail-start", true, "verify starter workspace fails verify.sh before replaying plan.json")
	taskID := fs.String("id", "", "optional single task ID filter")
	limit := fs.Int("limit", 0, "optional max number of tasks")
	skipFrom := fs.String("skip-from", "", "comma-separated JSONL paths/globs of already-replayed task_ids to skip")
	resume := fs.Bool("resume", false, "skip task_ids already in -out and append new results instead of overwriting")
	_ = fs.Parse(args)

	piContract, err := contract.LoadContract(*contractPath)
	if err != nil {
		return fmt.Errorf("load contract %s: %w", *contractPath, err)
	}

	specs, errs := task.LoadDir(*tasksDir)
	if len(errs) > 0 {
		return fmt.Errorf("task validation failed with %d error(s); first: %v", len(errs), errs[0])
	}

	skipIDs := make(map[string]bool)
	if strings.TrimSpace(*skipFrom) != "" {
		for _, p := range expandCommaGlobs(*skipFrom) {
			if err := loadTaskIDsFromJSONL(p, skipIDs); err != nil {
				return fmt.Errorf("load -skip-from %s: %w", p, err)
			}
		}
	}
	if *resume {
		if _, err := os.Stat(*outPath); err == nil {
			if err := loadTaskIDsFromJSONL(*outPath, skipIDs); err != nil {
				return fmt.Errorf("load -resume %s: %w", *outPath, err)
			}
		}
	}

	var filtered []*task.Spec
	skippedCount := 0
	for _, s := range specs {
		if *taskID != "" && s.ID != *taskID {
			continue
		}
		if skipIDs[s.ID] {
			skippedCount++
			continue
		}
		if _, err := os.Stat(filepath.Join(s.Dir, "plan.json")); err != nil {
			continue
		}
		filtered = append(filtered, s)
	}
	if skippedCount > 0 {
		fmt.Printf("Skipping %d already-replayed task(s)\n", skippedCount)
	}
	if *limit > 0 && len(filtered) > *limit {
		filtered = filtered[:*limit]
	}
	if len(filtered) == 0 {
		if skippedCount > 0 {
			fmt.Printf("All matching tasks already replayed (skipped=%d).\n", skippedCount)
			return nil
		}
		return fmt.Errorf("no tasks with plan.json found under %s", *tasksDir)
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		return err
	}
	var outFile *os.File
	if *resume {
		outFile, err = os.OpenFile(*outPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	} else {
		outFile, err = os.Create(*outPath)
	}
	if err != nil {
		return err
	}
	defer outFile.Close()
	enc := json.NewEncoder(outFile)

	opts := dataset.ReplayOptions{
		Mode:           *mode,
		DockerImage:    *image,
		ContractPath:   *contractPath,
		ReplayScript:   *replayScript,
		CheckFailStart: *checkFailStart,
	}

	nw := *workers
	if nw < 1 {
		nw = 1
	}
	if nw > len(filtered) {
		nw = len(filtered)
	}

	jobs := make(chan *task.Spec, len(filtered))
	for _, s := range filtered {
		jobs <- s
	}
	close(jobs)

	var mu sync.Mutex
	var done, okCount, failCount, recoveryCount int
	var wg sync.WaitGroup
	ctx := context.Background()

	for w := 0; w < nw; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for spec := range jobs {
				res := dataset.ReplayTask(ctx, spec, piContract, opts)
				mu.Lock()
				done++
				if res.VerifyPassed && res.ContractValid && res.Record != nil {
					_ = enc.Encode(res.Record)
					okCount++
					recov := ""
					if res.Record.Metrics != nil && res.Record.Metrics.HasRecovery {
						recoveryCount++
						recov = " [recovery]"
					}
					fmt.Printf("[%d/%d] %s (%s): OK%s (%dms)\n", done, len(filtered), spec.ID, spec.Category, recov, res.DurationMs)
				} else {
					failCount++
					fmt.Printf("[%d/%d] %s (%s): FAIL (%dms) — %s\n", done, len(filtered), spec.ID, spec.Category, res.DurationMs, res.Error)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	fmt.Printf("\nReplay finished: ok=%d fail=%d recovery=%d -> %s\n", okCount, failCount, recoveryCount, *outPath)
	if failCount > 0 {
		return fmt.Errorf("%d task replay(s) failed", failCount)
	}
	return nil
}

func cmdCurate(args []string) error {
	fs := flag.NewFlagSet("curate", flag.ExitOnError)
	inFlag := fs.String("in", "", "comma-separated input JSONL paths or glob patterns (e.g. dataset/raw/*.jsonl)")
	outPath := fs.String("out", "dataset/curated/sft_v1.jsonl", "output curated SFT JSONL file")
	statsPath := fs.String("stats", "", "optional stats JSON output path (defaults to <out>_stats.json)")
	evalDir := fs.String("eval-dir", "tasks/eval,tasks/eval_hard", "comma-separated holdout eval directories for zero-leakage check")
	contractPath := fs.String("contract", "contract/pi_contract.json", "path to pi_contract.json")
	maxTokens := fs.Int("max-tokens", 16384, "maximum estimated tokens per trajectory")
	maxReasoning := fs.Int("max-reasoning-chars", 2400, "maximum reasoning_content chars per assistant turn")
	maxTurns := fs.Int("max-turns", 20, "maximum assistant turns per trajectory")
	disallowCJK := fs.Bool("disallow-cjk", true, "drop trajectories containing CJK characters in assistant text/reasoning")
	disallowBlindWrite := fs.Bool("disallow-blind-write", true, "drop trajectories that write/edit before inspecting via read/bash")
	_ = fs.Parse(args)

	if strings.TrimSpace(*inFlag) == "" {
		return fmt.Errorf("-in is required")
	}

	var inputs []string
	for _, pat := range strings.Split(*inFlag, ",") {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			continue
		}
		matches, err := filepath.Glob(pat)
		if err != nil || len(matches) == 0 {
			inputs = append(inputs, pat)
		} else {
			inputs = append(inputs, matches...)
		}
	}

	piContract, err := contract.LoadContract(*contractPath)
	if err != nil {
		return fmt.Errorf("load contract %s: %w", *contractPath, err)
	}

	var evalTasks []*task.Spec
	for _, ed := range strings.Split(*evalDir, ",") {
		ed = strings.TrimSpace(ed)
		if ed == "" {
			continue
		}
		if _, err := os.Stat(ed); err == nil {
			loaded, errs := task.LoadDir(ed)
			if len(errs) > 0 {
				return fmt.Errorf("load eval-dir %s: %v", ed, errs[0])
			}
			evalTasks = append(evalTasks, loaded...)
		}
	}

	stats, err := dataset.CurateFiles(inputs, *outPath, piContract, evalTasks, dataset.CurateOptions{
		MaxEstTokens:        *maxTokens,
		MaxReasoningPerTurn: *maxReasoning,
		MaxAssistantTurns:   *maxTurns,
		RequirePassed:       true,
		RequireToolCall:     true,
		DisallowCJK:         *disallowCJK,
		DisallowBlindWrite:  *disallowBlindWrite,
	})
	if err != nil {
		return err
	}

	sp := *statsPath
	if sp == "" {
		sp = strings.TrimSuffix(*outPath, filepath.Ext(*outPath)) + "_stats.json"
	}
	sb, _ := json.MarshalIndent(stats, "", "  ")
	_ = os.WriteFile(sp, append(sb, '\n'), 0o644)

	fmt.Printf("=== Curated SFT Dataset ===\n")
	fmt.Printf("Input:         %d\n", stats.InputTotal)
	fmt.Printf("Kept:          %d\n", stats.KeptTotal)
	fmt.Printf("Dropped:       %d %v\n", stats.DroppedTotal, stats.DropReasons)
	fmt.Printf("By category:   %v\n", stats.ByCategory)
	fmt.Printf("Recovery:      %d (%.1f%%)\n", stats.RecoveryCount, stats.RecoveryShare*100)
	fmt.Printf("Tools:         edit=%d (errors=%d), write=%d\n", stats.EditCallsTotal, stats.EditErrorsTotal, stats.WriteCallsTotal)
	fmt.Printf("Reasoning ch:  p50=%d p95=%d\n", stats.P50ReasoningChars, stats.P95ReasoningChars)
	fmt.Printf("Est tokens:    p50=%d p95=%d buckets=%v\n", stats.P50EstTokens, stats.P95EstTokens, stats.TokenBuckets)
	fmt.Printf("Saved -> %s (stats -> %s)\n", *outPath, sp)
	return nil
}

func expandCommaGlobs(flagVal string) []string {
	var out []string
	for _, pat := range strings.Split(flagVal, ",") {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			continue
		}
		matches, err := filepath.Glob(pat)
		if err != nil || len(matches) == 0 {
			out = append(out, pat)
		} else {
			out = append(out, matches...)
		}
	}
	return out
}

func loadTaskIDsFromJSONL(path string, dst map[string]bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(bytes.TrimPrefix(sc.Bytes(), []byte{0xEF, 0xBB, 0xBF}))
		if len(line) == 0 {
			continue
		}
		var rec struct {
			TaskID string `json:"task_id"`
		}
		if err := json.Unmarshal(line, &rec); err == nil && rec.TaskID != "" {
			dst[rec.TaskID] = true
		}
	}
	return sc.Err()
}
