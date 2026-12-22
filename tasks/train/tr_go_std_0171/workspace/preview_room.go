package strippredictor

import (
	"encoding/hex"
	"fmt"
	"maps"
	"sort"
	"strings"
)

type PreviewMode int

const (
	PreviewAll PreviewMode = iota
	PreviewChanged
	PreviewIssues
)

type Receipt struct {
	Label  string
	Old    string
	New    string
	Issue  string
	HadOld bool
}
type PreviewRoom struct {
	saved   map[string]string
	pending map[string]Receipt
}

func NewPreviewRoom() *PreviewRoom {
	return &PreviewRoom{saved: make(map[string]string), pending: make(map[string]Receipt)}
}

// Stage preserves the last committed output when a bad document is supplied.
// Another proposal for the same label replaces the pending proposal.
func (r *PreviewRoom) Stage(label, document string) (Receipt, error) {
	if label == "" || strings.TrimSpace(label) != label {
		return Receipt{}, fmt.Errorf("noncanonical label %q", label)
	}
	baseline, had := r.saved[label]
	result := Receipt{Label: label, Old: baseline, HadOld: had}
	next, err := StripPredictor(document)
	if err != nil {
		result.Issue = err.Error()
	} else {
		result.New = next
	}
	r.pending[label] = result
	return result, nil
}

// Preview is sorted so that identical batches have byte-for-byte identical manifests.
func (r *PreviewRoom) Preview(mode PreviewMode) []Receipt {
	var out []Receipt
	for _, row := range r.pending {
		switch mode {
		case PreviewAll:
		case PreviewChanged:
			if row.Issue != "" || (row.HadOld && row.Old == row.New) {
				continue
			}
		case PreviewIssues:
			if row.Issue == "" {
				continue
			}
		default:
			continue
		}
		out = append(out, row)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Label < out[b].Label })
	return out
}

// Apply is atomic: leave all proposals intact if any document still has an issue.
func (r *PreviewRoom) Apply() (int, error) {
	issues := r.Preview(PreviewIssues)
	if len(issues) > 0 {
		return 0, fmt.Errorf("%s: %s", issues[0].Label, issues[0].Issue)
	}
	changed := 0
	for key, row := range r.pending {
		if !row.HadOld || row.New != row.Old {
			changed++
		}
		r.saved[key] = row.New
	}
	clear(r.pending)
	return changed, nil
}
func (r *PreviewRoom) Withdraw(key string) bool {
	_, exists := r.pending[key]
	delete(r.pending, key)
	return exists
}
func (r *PreviewRoom) Snapshot() map[string]string { return maps.Clone(r.saved) }

// Sample inspects a single component of the accepted frame, rather than reopening the
// input TIFF. Row, pixel and component are zero-based. The caller provides the channel
// count from the inspected header; reject arguments that cannot address a complete pixel.
func (r *PreviewRoom) Sample(label string, row, pixel, component, channels int) (byte, error) {
	snapshot, ok := r.saved[label]
	if !ok {
		return 0, fmt.Errorf("no committed frame %q", label)
	}
	if row < 0 || pixel < 0 || channels < 1 || channels > 4 || component < 0 || component >= channels {
		return 0, fmt.Errorf("invalid sample coordinates")
	}
	rows := strings.Split(snapshot, "/")
	if row >= len(rows) {
		return 0, fmt.Errorf("row outside frame")
	}
	scanline, err := hex.DecodeString(rows[row])
	if err != nil {
		return 0, err
	}
	if len(scanline)%channels != 0 || pixel >= len(scanline)/channels {
		return 0, fmt.Errorf("incomplete or absent pixel")
	}
	return scanline[pixel+component], nil
}
