package savepointstack

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"sort"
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
		output, err := SavepointStack(string(data))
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

func (r Inventory) acceptedState(path string) (map[string]string, error) {
	for _, row := range r.Findings {
		if row.Relative != path {
			continue
		}
		if row.Kind != "ok" {
			return nil, fmt.Errorf("rejected journal %q", path)
		}
		kv := map[string]string{}
		if row.Output != "" {
			for _, pair := range strings.Split(row.Output, ",") {
				k, v, ok := strings.Cut(pair, "=")
				if !ok {
					return nil, fmt.Errorf("invalid stored pair")
				}
				kv[k] = v
			}
		}
		return kv, nil
	}
	return nil, fmt.Errorf("missing journal %q", path)
}

// CompareKeys lists the names affected by moving between two complete accepted states.
func (r Inventory) CompareKeys(before, after string) ([]string, error) {
	previous, e := r.acceptedState(before)
	if e != nil {
		return nil, e
	}
	next, e := r.acceptedState(after)
	if e != nil {
		return nil, e
	}
	names := map[string]bool{}
	for k, v := range previous {
		if n, ok := next[k]; ok && n != v {
			names[k] = true
		}
	}
	for k := range next {
		if _, ok := previous[k]; !ok {
			names[k] = true
		}
	}
	keys := make([]string, 0, len(names))
	for k := range names {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys, nil
}
