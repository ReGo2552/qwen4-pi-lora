package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type Span struct{ Start, End int }

func parseSpan(line string) (Span, error) {
	a, b, ok := strings.Cut(line, "..")
	if !ok {
		return Span{}, fmt.Errorf("missing delimiter")
	}
	lo, e := strconv.Atoi(strings.TrimSpace(a))
	if e != nil {
		return Span{}, e
	}
	hi, e := strconv.Atoi(strings.TrimSpace(b))
	if e != nil {
		return Span{}, e
	}
	if lo < 0 || hi < lo || hi > 1000000 {
		return Span{}, fmt.Errorf("invalid range")
	}
	return Span{lo, hi}, nil
}
func WriteRanges(in io.Reader, out io.Writer) error {
	var spans []Span
	s := bufio.NewScanner(in)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" {
			continue
		}
		r, e := parseSpan(line)
		if e != nil {
			return e
		}
		spans = append(spans, r)
	}
	if e := s.Err(); e != nil {
		return e
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].Start < spans[j].Start })
	var merged []Span
	for _, r := range spans {
		n := len(merged)
		if n == 0 || r.Start > merged[n-1].End {
			merged = append(merged, r)
		} else if r.End >= r.Start {
			merged[n-1].End = r.End
		}
	}
	for _, r := range merged {
		if _, e := fmt.Fprintf(out, "%d..%d\n", r.Start, r.End); e != nil {
			return e
		}
	}
	return nil
}
