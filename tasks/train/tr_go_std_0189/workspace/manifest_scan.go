package bearoffturn

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

// FileFinding keeps invalid documents separate from failures to read the package.
type FileFinding struct {
	Relative string
	Kind     string
	Output   string
	Reason   string
}
type Inventory struct {
	Findings   []FileFinding
	Successful int
	Rejected   int
}

// ScanManifest resolves a list of input names against a read-only filesystem.
// Empty or repeated names are rejected before anything is opened; a missing file is a
// package-level error. Document errors are local to the row and do not abort the scan.
func ScanManifest(source fs.FS, names []string) (Inventory, error) {
	seen := map[string]bool{}
	for pos, name := range names {
		if name == "." || !fs.ValidPath(name) {
			return Inventory{}, fmt.Errorf("file %d has invalid path %q", pos, name)
		}
		if seen[name] {
			return Inventory{}, fmt.Errorf("repeated manifest entry: %q", name)
		}
		seen[name] = true
	}
	var result Inventory
	for _, name := range names {
		data, err := fs.ReadFile(source, name)
		if err != nil {
			return Inventory{}, fmt.Errorf("read %q: %w", name, err)
		}
		output, err := BearoffTurn(string(data))
		row := FileFinding{Relative: name}
		if err != nil {
			row.Kind = "rejected"
			row.Reason = err.Error()
			result.Rejected++
		} else {
			row.Kind = "ok"
			row.Output = output
			result.Successful++
		}
		result.Findings = append(result.Findings, row)
	}
	return result, nil
}

// ForDisplay returns a private sorted copy; the operator can still inspect the
// manifest order in Findings. Rejected rows are grouped first, sorted by path.
func (r Inventory) ForDisplay(onlyRejected bool) []FileFinding {
	rows := make([]FileFinding, 0, len(r.Findings))
	for _, v := range r.Findings {
		if !onlyRejected || v.Kind == "rejected" {
			rows = append(rows, v)
		}
	}
	sort.SliceStable(rows, func(a, b int) bool {
		x, y := rows[a], rows[b]
		if x.Kind != y.Kind {
			return x.Kind == "rejected"
		}
		return x.Relative < y.Relative
	})
	return rows
}

// ExportFindings emits one complete JSON object per finding and reports the first write error.
func ExportFindings(w io.Writer, rows []FileFinding) error {
	enc := json.NewEncoder(w)
	for i, row := range rows {
		if err := enc.Encode(row); err != nil {
			return fmt.Errorf("finding %d: %w", i, err)
		}
	}
	return nil
}

// BestTurn ranks accepted candidate boards by the number of playable dice first.
// A short move with high pips must not outrank a longer legal sequence.
func (r Inventory) BestTurn() (string, error) {
	file := ""
	maxMoves, maxPips := -1, -1
	for _, row := range r.Findings {
		if row.Kind != "ok" {
			continue
		}
		m, s, ok := strings.Cut(row.Output, ":")
		moves, e := strconv.Atoi(m)
		pips, f := strconv.Atoi(s)
		if !ok || e != nil || f != nil || moves < 0 || pips < 0 {
			return "", fmt.Errorf("malformed score in %q", row.Relative)
		}
		if pips > maxPips || pips == maxPips && (moves > maxMoves || moves == maxMoves && row.Relative < file) {
			file, maxMoves, maxPips = row.Relative, moves, pips
		}
	}
	if maxMoves < 0 {
		return "", fmt.Errorf("no valid board states")
	}
	return file, nil
}
