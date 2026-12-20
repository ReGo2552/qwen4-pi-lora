package task

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDirAndDisjoint(t *testing.T) {
	root := t.TempDir()
	makeTask := func(split, name, id string) {
		dir := filepath.Join(root, split, name)
		_ = os.MkdirAll(filepath.Join(dir, "workspace"), 0o755)
		_ = os.MkdirAll(filepath.Join(dir, "verify"), 0o755)
		_ = os.WriteFile(filepath.Join(dir, "verify", "verify.sh"), []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755)
		_ = os.WriteFile(filepath.Join(dir, "task.json"), []byte(`{
			"id": "`+id+`",
			"category": "go",
			"tags": ["concurrency"],
			"difficulty": "medium",
			"max_turns": 12,
			"timeout_sec": 120,
			"prompt": "Fix the bug"
		}`), 0o644)
	}

	makeTask("eval", "t1", "go_0001")
	makeTask("train", "t2", "go_0002")
	makeTask("train", "t3", "go_0001")

	evalTasks, errs := LoadDir(filepath.Join(root, "eval"))
	if len(errs) != 0 || len(evalTasks) != 1 {
		t.Fatalf("eval load: got %d tasks, errs=%v", len(evalTasks), errs)
	}
	trainTasks, errs := LoadDir(filepath.Join(root, "train"))
	if len(errs) != 0 || len(trainTasks) != 2 {
		t.Fatalf("train load: got %d tasks, errs=%v", len(trainTasks), errs)
	}
	overlaps := CheckDisjoint(evalTasks, trainTasks)
	if len(overlaps) != 1 || overlaps[0] != "go_0001" {
		t.Fatalf("expected overlap [go_0001], got %v", overlaps)
	}
}
