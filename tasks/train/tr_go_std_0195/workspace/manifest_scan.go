package argumentuses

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
		output, err := ArgumentUses(string(data))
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

// PrintableLike lists entries that can be emitted with the reference argument vector.
// The canonical resolver output already incorporates placeholder aliases and star operands.
func (r Inventory) PrintableLike(reference string) ([]string, error) {
	signature := ""
	found := false
	for _, entry := range r.Findings {
		if entry.Relative == reference {
			if entry.Kind != "ok" {
				return nil, fmt.Errorf("reference rejected")
			}
			signature = entry.Output
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("reference %q is absent", reference)
	}
	paths := make([]string, 0)
	for _, entry := range r.Findings {
		if entry.Relative == reference || entry.Kind != "ok" {
			continue
		}
		if strings.Count(entry.Output, ",") == strings.Count(signature, ",") {
			paths = append(paths, entry.Relative)
		}
	}
	sort.Strings(paths)
	return paths, nil
}
