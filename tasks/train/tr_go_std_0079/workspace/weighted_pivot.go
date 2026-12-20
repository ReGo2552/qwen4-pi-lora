package main

import (
	"bytes"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

func wireWeightedPivot(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertWeightedPivot(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	type reading struct{ v, w int }
	var a []reading
	total := 0
	for _, tok := range strings.Fields(string(b)) {
		p, q, ok := strings.Cut(tok, ":")
		v, e := strconv.Atoi(p)
		w, f := strconv.Atoi(q)
		if !ok || e != nil || f != nil || v < -1000000 || v > 1000000 || w < 1 || w > 1000000-total {
			return fmt.Errorf("bad sample")
		}
		a = append(a, reading{v, w})
		total += w
	}
	if len(a) == 0 {
		return fmt.Errorf("empty sample")
	}
	sort.Slice(a, func(i, j int) bool { return a[i].v < a[j].v })
	limit := total/2 + 1
	sum := 0
	for _, r := range a {
		sum += r.w
		if sum >= limit {
			_, e = io.WriteString(dst, strconv.Itoa(r.v))
			return e
		}
	}
	return fmt.Errorf("missing median")
}
func WeightedPivot(input string) (string, error) {

	raw, err := wireWeightedPivot(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertWeightedPivot(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
