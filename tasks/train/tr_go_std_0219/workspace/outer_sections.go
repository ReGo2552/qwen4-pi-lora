package outersections

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

func AbsoluteStart(s *io.SectionReader) int64 {
	var pos int64
	for {
		parent, off, _ := s.Outer()
		pos = off
		next, ok := parent.(*io.SectionReader)
		if !ok {
			return pos
		}
		s = next
	}
}

// OuterSections is the entry point used by the local smoke tests.
func OuterSections(raw string) (string, error) {

	source, p, ok := strings.Cut(raw, "\n")
	if !ok {
		return "", fmt.Errorf("missing range")
	}
	fields := strings.Fields(p)
	if len(fields) != 4 {
		return "", fmt.Errorf("four numbers required")
	}
	a := [4]int64{}
	for j, s := range fields {
		n, e := strconv.ParseInt(s, 10, 32)
		if e != nil || n < 0 {
			return "", fmt.Errorf("range %d", j)
		}
		a[j] = n
	}
	if a[0]+a[1] > int64(len(source)) || a[2]+a[3] > a[1] {
		return "", fmt.Errorf("range exceeds parent")
	}
	outer := io.NewSectionReader(strings.NewReader(source), a[0], a[1])
	inner := io.NewSectionReader(outer, a[2], a[3])
	off := AbsoluteStart(inner)
	b, e := io.ReadAll(inner)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%d:%x", off, b), nil
}
