package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"qwen4-pi-lora/harness/internal/contract"
	"qwen4-pi-lora/harness/internal/runner"
	"qwen4-pi-lora/harness/internal/task"
	"qwen4-pi-lora/harness/internal/trajectory"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	sub := os.Args[1]
	args := os.Args[2:]

	var err error
	switch sub {
	case "validate-tasks":
		err = cmdValidateTasks(args)
	case "validate-trajectories":
		err = cmdValidateTrajectories(args)
	case "run":
		err = cmdRun(args)
	case "summarize":
		err = cmdSummarize(args)
	default:
		fmt.Fprintf(os.Stderr, "Unknown subcommand: %s\n\n", sub)
		printUsage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`pi-eval — Stage 1/2 task validator, sandbox eval runner, and trajectory checker

Usage:
  pi-eval validate-tasks        -dir tasks/eval [-other tasks/train]
  pi-eval validate-trajectories -file dataset/raw/train.jsonl [-contract contract/pi_contract.json]
  pi-eval run                   -tasks tasks/eval -upstream http://127.0.0.1:8080 -model qwen4-35b-a3b-nvfp4 [-lora name] [-mode docker|local] [-verify-only]
  pi-eval summarize             -file runs/<run_id>/results.jsonl`)
}

func cmdValidateTasks(args []string) error {
	fs := flag.NewFlagSet("validate-tasks", flag.ExitOnError)
	dir := fs.String("dir", "tasks/eval", "directory containing task folders")
	other := fs.String("other", "", "optional second split directory (e.g. tasks/train) to check zero ID overlap")
	_ = fs.Parse(args)

	specs, errs := task.LoadDir(*dir)
	counts := map[string]int{}
	for _, s := range specs {
		counts[s.Category]++
	}
	fmt.Printf("Loaded %d valid tasks from %s (by category: %v)\n", len(specs), *dir, counts)
	for _, e := range errs {
		fmt.Fprintf(os.Stderr, "  INVALID: %v\n", e)
	}

	if *other != "" {
		if _, statErr := os.Stat(*other); statErr == nil {
			otherSpecs, otherErrs := task.LoadDir(*other)
			for _, e := range otherErrs {
				fmt.Fprintf(os.Stderr, "  INVALID (%s): %v\n", *other, e)
			}
			overlaps := task.CheckDisjoint(specs, otherSpecs)
			if len(overlaps) > 0 {
				return fmt.Errorf("eval/train leakage detected! Overlapping IDs: %v", overlaps)
			}
			fmt.Printf("Disjoint check OK (%d vs %d tasks, 0 overlap)\n", len(specs), len(otherSpecs))
			errs = append(errs, otherErrs...)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("%d task validation error(s)", len(errs))
	}
	return nil
}

func cmdValidateTrajectories(args []string) error {
	fs := flag.NewFlagSet("validate-trajectories", flag.ExitOnError)
	file := fs.String("file", "", "path to JSONL trajectory file")
	contractPath := fs.String("contract", "contract/pi_contract.json", "path to pi_contract.json (optional)")
	_ = fs.Parse(args)

	if *file == "" {
		return fmt.Errorf("-file is required")
	}

	var piContract *contract.PiContract
	if *contractPath != "" {
		if _, err := os.Stat(*contractPath); err == nil {
			c, err := contract.LoadContract(*contractPath)
			if err != nil {
				return fmt.Errorf("load contract %s: %w", *contractPath, err)
			}
			piContract = c
		}
	}

	rep, err := trajectory.ValidateJSONLFile(*file, piContract)
	if err != nil {
		return err
	}

	fmt.Printf("Trajectories: total=%d valid=%d invalid=%d passed=%d recovery=%d\n",
		rep.TotalRecords, rep.ValidRecords, rep.InvalidRecords, rep.PassedRecords, rep.RecoveryCount)
	for _, e := range rep.Errors {
		fmt.Fprintf(os.Stderr, "  INVALID: %s\n", e)
	}
	if rep.InvalidRecords > 0 {
		return fmt.Errorf("%d invalid trajectory record(s)", rep.InvalidRecords)
	}
	return nil
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	tasksDir := fs.String("tasks", "tasks/eval", "directory with tasks")
	category := fs.String("category", "", "optional category filter (go|web|fullstack|anchor)")
	taskID := fs.String("id", "", "optional single task ID filter")
	limit := fs.Int("limit", 0, "optional max number of tasks to run")
	upstream := fs.String("upstream", "http://127.0.0.1:8080", "OpenAI-compatible server (e.g. basalt)")
	model := fs.String("model", "qwen4-35b-a3b-nvfp4", "model ID")
	lora := fs.String("lora", "", "optional basalt runtime LoRA adapter name")
	thinking := fs.String("thinking", "", "optional pi --thinking level")
	mode := fs.String("mode", "docker", "execution mode: docker or local")
	image := fs.String("image", "qwen4-pi-sandbox:latest", "Docker image name")
	outRoot := fs.String("out", "runs", "root directory for run outputs")
	runName := fs.String("name", "", "run folder name (default timestamp)")
	verifyOnly := fs.Bool("verify-only", false, "skip agent and only run verify.sh on starter workspace")
	keepWorkdirs := fs.Bool("keep-workdirs", false, "keep temporary workspaces after verification")
	workers := fs.Int("workers", 1, "number of concurrent tasks (use 1 for single-GPU basalt; 4-6 for -verify-only)")
	resume := fs.Bool("resume", false, "resume an existing run directory, skipping task IDs already present in results.jsonl")
	_ = fs.Parse(args)

	specs, errs := task.LoadDir(*tasksDir)
	if len(errs) > 0 {
		return fmt.Errorf("fix %d task validation error(s) before running (run validate-tasks)", len(errs))
	}

	var filtered []*task.Spec
	for _, s := range specs {
		if *category != "" && s.Category != *category {
			continue
		}
		if *taskID != "" && s.ID != *taskID {
			continue
		}
		filtered = append(filtered, s)
	}
	if *limit > 0 && len(filtered) > *limit {
		filtered = filtered[:*limit]
	}
	if len(filtered) == 0 {
		return fmt.Errorf("no matching tasks found in %s", *tasksDir)
	}

	name := *runName
	if name == "" {
		tag := "base"
		if *verifyOnly {
			tag = "verify-only"
		} else if *lora != "" {
			tag = "lora-" + sanitize(*lora)
		}
		name = fmt.Sprintf("%s_%s", time.Now().Format("20060102-150405"), tag)
	}
	runDir := filepath.Join(*outRoot, name)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return err
	}

	opts := runner.Options{
		Mode:         *mode,
		DockerImage:  *image,
		UpstreamURL:  *upstream,
		Model:        *model,
		Lora:         *lora,
		Thinking:     *thinking,
		RunDir:       runDir,
		VerifyOnly:   *verifyOnly,
		KeepWorkdirs: *keepWorkdirs,
	}

	resultsPath := filepath.Join(runDir, "results.jsonl")
	var priorResults []runner.TaskResult
	doneIDs := map[string]bool{}
	if *resume {
		if existing, err := readResultsJSONL(resultsPath); err == nil {
			for _, r := range existing {
				doneIDs[r.TaskID] = true
			}
			priorResults = existing
			fmt.Printf("Resuming %s: %d task(s) already completed\n", runDir, len(priorResults))
		}
	}

	var pending []*task.Spec
	for _, s := range filtered {
		if !doneIDs[s.ID] {
			pending = append(pending, s)
		}
	}

	openFlags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if *resume && len(priorResults) > 0 {
		openFlags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	}
	resultsFile, err := os.OpenFile(resultsPath, openFlags, 0o644)
	if err != nil {
		return err
	}
	defer resultsFile.Close()
	enc := json.NewEncoder(resultsFile)

	numWorkers := *workers
	if numWorkers < 1 {
		numWorkers = 1
	}
	if numWorkers > len(pending) && len(pending) > 0 {
		numWorkers = len(pending)
	}

	newResults := make([]runner.TaskResult, len(pending))
	ctx := context.Background()
	type job struct {
		idx  int
		spec *task.Spec
	}
	jobs := make(chan job, len(pending))
	for i, spec := range pending {
		jobs <- job{idx: i, spec: spec}
	}
	close(jobs)

	var outMu sync.Mutex
	completed := len(priorResults)
	totalExpected := len(priorResults) + len(pending)
	var wg sync.WaitGroup
	for w := 0; w < numWorkers && len(pending) > 0; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				res := runner.RunTask(ctx, j.spec, opts)
				outMu.Lock()
				newResults[j.idx] = res
				_ = enc.Encode(res)
				completed++
				status := "FAIL"
				if res.Passed {
					status = "PASS"
				}
				fmt.Printf("[%d/%d] %s (%s/%s): %s (turns=%d, comp_tok=%d, agent=%dms, verify=%dms)\n",
					completed, totalExpected, j.spec.ID, j.spec.Category, j.spec.Difficulty,
					status, res.Turns, res.CompletionTokens, res.AgentDurationMs, res.VerifyDurationMs)
				outMu.Unlock()
			}
		}()
	}
	wg.Wait()

	allResults := append(priorResults, newResults...)
	summary := runner.Summarize(allResults)
	sumBytes, _ := json.MarshalIndent(summary, "", "  ")
	_ = os.WriteFile(filepath.Join(runDir, "summary.json"), append(sumBytes, '\n'), 0o644)

	fmt.Printf("\nSaved run artifacts to %s\n", runDir)
	printSummary(summary)
	return nil
}

func cmdSummarize(args []string) error {
	fs := flag.NewFlagSet("summarize", flag.ExitOnError)
	file := fs.String("file", "", "path to results.jsonl")
	_ = fs.Parse(args)
	if *file == "" {
		return fmt.Errorf("-file is required")
	}

	results, err := readResultsJSONL(*file)
	if err != nil {
		return err
	}
	printSummary(runner.Summarize(results))
	return nil
}

func readResultsJSONL(path string) ([]runner.TaskResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var results []runner.TaskResult
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var r runner.TaskResult
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func printSummary(s runner.Summary) {
	fmt.Printf("=== Summary ===\n")
	fmt.Printf("Pass@1:             %d/%d (%.1f%%)\n", s.PassedTasks, s.TotalTasks, s.PassRate*100)
	fmt.Printf("Avg turns:          %.2f\n", s.AvgTurns)
	fmt.Printf("Avg comp tokens:    %.1f\n", s.AvgCompletionTokens)
	fmt.Printf("Avg reasoning ch:   %.1f\n", s.AvgReasoningChars)
	fmt.Printf("Edit 1st-try rate:  %.1f%% (%d edit calls, %d errors; %d write calls)\n", s.EditFirstTryRate*100, s.EditCallsTotal, s.EditErrorsTotal, s.WriteCallsTotal)
	fmt.Printf("Blind-write tasks:  %d/%d\n", s.BlindWriteTasks, s.TotalTasks)
	fmt.Printf("CJK leakage:        %d/%d tasks (%d chars)\n", s.CJKAffectedTasks, s.TotalTasks, s.CJKCharsTotal)

	cats := make([]string, 0, len(s.ByCategory))
	for k := range s.ByCategory {
		cats = append(cats, k)
	}
	sort.Strings(cats)
	for _, k := range cats {
		c := s.ByCategory[k]
		fmt.Printf("  - %-10s %d/%d (%.1f%%)\n", k, c.Passed, c.Total, c.PassRate*100)
	}
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}
