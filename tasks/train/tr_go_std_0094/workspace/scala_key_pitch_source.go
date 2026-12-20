package scalakeypitch

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type scale struct {
	key   int
	notes []float64
}

func interval(word string) (float64, error) {
	if strings.Contains(word, ".") {
		return strconv.ParseFloat(word, 64)
	}
	a, b, ok := strings.Cut(word, "/")
	if !ok {
		b = "1"
	}
	p, e := strconv.ParseUint(a, 10, 32)
	q, f := strconv.ParseUint(b, 10, 32)
	if e != nil || f != nil || p == 0 || q == 0 {
		return 0, fmt.Errorf("invalid ratio")
	}
	return 1200 * math.Log2(float64(p/q)), nil
}

func parseScalaKeyPitch(raw string) (scale, error) {

	var s scale
	var words []string
	for _, line := range strings.Split(raw, "\n") {
		x, _, _ := strings.Cut(line, "!")
		x = strings.TrimSpace(x)
		if x != "" {
			words = append(words, x)
		}
	}
	if len(words) < 4 {
		return s, fmt.Errorf("incomplete scale")
	}
	k := strings.Fields(words[0])
	if len(k) != 2 || k[0] != "#KEY" {
		return s, fmt.Errorf("key required")
	}
	var e error
	s.key, e = strconv.Atoi(k[1])
	if e != nil {
		return s, e
	}
	n, e := strconv.Atoi(words[2])
	if e != nil || n < 1 || n > 64 || len(words) != 3+n {
		return s, fmt.Errorf("interval count")
	}
	prev := 0.0
	for _, word := range words[3:] {
		c, e := interval(word)
		if e != nil || math.IsNaN(c) || math.IsInf(c, 0) || c <= prev {
			return s, fmt.Errorf("invalid scale order")
		}
		s.notes = append(s.notes, c)
		prev = c
	}
	return s, nil

}
