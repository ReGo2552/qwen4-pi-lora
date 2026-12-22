package releaseoverlay

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeReleaseOverlay(doc document) (string, error) {

	choice := ""
	rank := -1
	for _, p := range doc.Entries {
		if p == doc.Request && rank < 0 {
			rank = 0
			choice = p
			continue
		}
		if !doc.multi || strings.HasPrefix(doc.Request, "META-INF/") {
			continue
		}
		suffix, ok := strings.CutPrefix(p, "META-INF/versions/")
		if !ok {
			continue
		}
		ver, name, ok := strings.Cut(suffix, "/")
		n, e := strconv.Atoi(ver)
		if !ok || e != nil || strconv.Itoa(n) != ver || name != doc.Request || n < 9 || n > doc.Runtime || n == rank {
			continue
		}
		rank = n
		choice = p
	}
	if rank < 0 {
		return "", fmt.Errorf("resource not found")
	}
	return choice, nil
}

// ReleaseOverlay reports the outcome for a complete input; failed parses never return partial data.
func ReleaseOverlay(raw string) (string, error) {
	doc, err := decodeReleaseOverlay(raw)
	if err != nil {
		return "", err
	}
	return materializeReleaseOverlay(doc)
}
