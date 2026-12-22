package timelinerepeat

import (
	"fmt"
	"strings"
)

func materializeTimelineRepeat(doc document) (string, error) {

	at := 0
	var out []string
	for i, s := range doc.Timeline {
		if s.T != nil {
			if *s.T < at {
				return "", fmt.Errorf("segment overlaps previous")
			}
			at = *s.T
		}
		count := s.R + 1
		if s.R == -1 {
			bound := doc.End
			if i+1 < len(doc.Timeline) {
				next := doc.Timeline[i+1]
				if next.T == nil {
					return "", fmt.Errorf("unbounded intermediate repeat")
				}
				bound = max(bound, *next.T)
			}
			if bound <= at || (bound-at)%s.D != 0 {
				return "", fmt.Errorf("inexact repeat boundary")
			}
			count = (bound - at) / s.D
		}
		if count > 1000-len(out) || count > (doc.End-at)/s.D {
			return "", fmt.Errorf("expansion out of bounds")
		}
		for n := 0; n < count; n++ {
			out = append(out, fmt.Sprintf("%d@%d+%d", doc.StartNumber+len(out), at, s.D))
			at += s.D
		}
	}
	return strings.Join(out, ","), nil
}

// TimelineRepeat reports the outcome for a complete input; failed parses never return partial data.
func TimelineRepeat(raw string) (string, error) {
	doc, err := decodeTimelineRepeat(raw)
	if err != nil {
		return "", err
	}
	return materializeTimelineRepeat(doc)
}
