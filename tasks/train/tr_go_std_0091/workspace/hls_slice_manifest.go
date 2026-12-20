package hlsslicemanifest

import (
	"fmt"
	"math"
	"strings"
)

func describeHlsSliceManifest(doc []clip) (string, error) {

	var prev string
	var end int64
	var lines []string
	for _, part := range doc {
		if part.whole {
			lines = append(lines, part.uri+" all")
			continue
		}
		start := part.start
		if part.automatic {
			if prev != part.uri {
				return "", fmt.Errorf("implicit range has no matching predecessor")
			}
			start = end
		}
		if part.length > math.MaxInt64-start {
			return "", fmt.Errorf("range overflow")
		}
		end = start + part.length
		prev = part.uri
		lines = append(lines, fmt.Sprintf("%s %d:%d", part.uri, start, end))
	}
	return strings.Join(lines, "\n"), nil

}

// HlsSliceManifest validates a complete document before releasing the resulting report.
func HlsSliceManifest(raw string) (string, error) {
	doc, err := parseHlsSliceManifest(raw)
	if err != nil {
		return "", err
	}
	return describeHlsSliceManifest(doc)
}
