package task

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var validCategories = map[string]bool{
	"go":        true,
	"web":       true,
	"fullstack": true,
	"anchor":    true,
}

var validDifficulties = map[string]bool{
	"easy":   true,
	"medium": true,
	"hard":   true,
}

// Spec describes a single benchmark or training task (task.json).
type Spec struct {
	ID         string   `json:"id"`
	Category   string   `json:"category"`
	Tags       []string `json:"tags"`
	Difficulty string   `json:"difficulty"`
	Language   string   `json:"language,omitempty"`
	MaxTurns   int      `json:"max_turns"`
	TimeoutSec int      `json:"timeout_sec"`
	Prompt     string   `json:"prompt"`

	// Runtime paths populated by LoadDir (not serialized).
	Dir          string `json:"-"`
	WorkspaceDir string `json:"-"`
	VerifyDir    string `json:"-"`
	VerifyScript string `json:"-"`
}

// Validate checks task.json fields and required directory structure.
func (s *Spec) Validate() error {
	var errs []string
	if strings.TrimSpace(s.ID) == "" {
		errs = append(errs, "id is required")
	}
	if !validCategories[s.Category] {
		errs = append(errs, fmt.Sprintf("invalid category %q (want go|web|fullstack|anchor)", s.Category))
	}
	if !validDifficulties[s.Difficulty] {
		errs = append(errs, fmt.Sprintf("invalid difficulty %q (want easy|medium|hard)", s.Difficulty))
	}
	if s.MaxTurns <= 0 {
		errs = append(errs, "max_turns must be > 0")
	}
	if s.TimeoutSec <= 0 {
		errs = append(errs, "timeout_sec must be > 0")
	}
	if strings.TrimSpace(s.Prompt) == "" {
		errs = append(errs, "prompt is required")
	}
	if s.WorkspaceDir != "" {
		st, err := os.Stat(s.WorkspaceDir)
		if err != nil || !st.IsDir() {
			errs = append(errs, "workspace/ directory missing")
		}
	}
	if s.VerifyScript != "" {
		st, err := os.Stat(s.VerifyScript)
		if err != nil || st.IsDir() || st.Size() == 0 {
			errs = append(errs, "verify/verify.sh missing or empty")
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("task %q invalid: %s", s.ID, strings.Join(errs, "; "))
	}
	return nil
}

// LoadTask loads and validates a single task directory containing task.json.
func LoadTask(taskDir string) (*Spec, error) {
	specPath := filepath.Join(taskDir, "task.json")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", specPath, err)
	}
	var spec Spec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return nil, fmt.Errorf("parse %s: %w", specPath, err)
	}
	spec.Dir = taskDir
	spec.WorkspaceDir = filepath.Join(taskDir, "workspace")
	spec.VerifyDir = filepath.Join(taskDir, "verify")
	spec.VerifyScript = filepath.Join(spec.VerifyDir, "verify.sh")
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	return &spec, nil
}

// LoadDir recursively discovers all task.json files under rootDir and validates uniqueness.
func LoadDir(rootDir string) ([]*Spec, []error) {
	var specs []*Spec
	var errs []error
	seen := map[string]string{}

	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, walkErr)
			return nil
		}
		if d.IsDir() {
			if d.Name() == "workspace" || d.Name() == "verify" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "task.json" {
			return nil
		}
		dir := filepath.Dir(path)
		spec, err := LoadTask(dir)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			return nil
		}
		if prev, dup := seen[spec.ID]; dup {
			errs = append(errs, fmt.Errorf("duplicate task id %q in %s and %s", spec.ID, prev, dir))
			return nil
		}
		seen[spec.ID] = dir
		specs = append(specs, spec)
		return nil
	})
	if err != nil {
		errs = append(errs, err)
	}

	sort.Slice(specs, func(i, j int) bool { return specs[i].ID < specs[j].ID })
	return specs, errs
}

// CheckDisjoint verifies that no task ID appears in both eval and train splits.
func CheckDisjoint(evalTasks, trainTasks []*Spec) []string {
	evalIDs := make(map[string]bool, len(evalTasks))
	for _, t := range evalTasks {
		evalIDs[t.ID] = true
	}
	var overlaps []string
	for _, t := range trainTasks {
		if evalIDs[t.ID] {
			overlaps = append(overlaps, t.ID)
		}
	}
	sort.Strings(overlaps)
	return overlaps
}
