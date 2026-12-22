package tenthframe

import (
	"fmt"
	"maps"
	"sort"
	"strconv"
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
	next, err := TenthFrame(document)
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

// FrameGain returns the selected frame's own score (with bonuses) as opposed to
// its running total. The requested frame is one-based, matching the printed scorecard.
func (r *PreviewRoom) FrameGain(label string, frame int) (int, error) {
	if frame < 1 || frame > 10 {
		return 0, fmt.Errorf("frame out of range")
	}
	report, ok := r.saved[label]
	if !ok {
		return 0, fmt.Errorf("scorecard is not committed")
	}
	fields := strings.Fields(report)
	if len(fields) != 10 {
		return 0, fmt.Errorf("incomplete scorecard")
	}
	var last int
	for i, s := range fields {
		total, e := strconv.Atoi(s)
		if e != nil || total < last {
			return 0, fmt.Errorf("invalid cumulative score at %d", i+1)
		}
		if i+1 == frame {
			return total, nil
		}
		last = total
	}
	return 0, fmt.Errorf("frame missing")
}
