package committedframes

import (
	"slices"
	"strings"
)

func materializeCommittedFrames(doc document) (string, error) {

	pages := slices.Clone(doc.Base)
	pending := map[int]string{}
	for _, f := range doc.Frames {
		if _, exists := pending[f.Page]; !exists {
			pending[f.Page] = f.Value
		}
		if f.CommitSize == 0 {
			continue
		}
		next := make([]string, f.CommitSize)
		for j := range next {
			if v, ok := pending[j+1]; ok {
				next[j] = v
			} else if j < len(pages) {
				next[j] = pages[j]
			} else {
				next[j] = "-"
			}
		}
		pages = next
		clear(pending)
	}
	return strings.Join(pages, ","), nil
}

// CommittedFrames reports the outcome for a complete input; failed parses never return partial data.
func CommittedFrames(raw string) (string, error) {
	doc, err := decodeCommittedFrames(raw)
	if err != nil {
		return "", err
	}
	return materializeCommittedFrames(doc)
}
