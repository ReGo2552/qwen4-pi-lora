package captions

import (
	"fmt"
	"sort"
)

type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

func (s Span) Len() int            { return s.End - s.Start }
func (s Span) Empty() bool         { return s.Start >= s.End }
func (s Span) Contains(p int) bool { return s.Start <= p && p < s.End }
func (s Span) Valid(n int) bool    { return s.Start >= 0 && s.Start <= s.End && s.End <= n }
func (s Span) Intersect(t Span) (Span, bool) {
	v := Span{Start: max(s.Start, t.Start), End: min(s.End, t.End)}
	if v.Empty() {
		return Span{}, false
	}
	return v, true
}
func (s Span) Shift(n int) Span { return Span{s.Start + n, s.End + n} }
func (s Span) String() string   { return fmt.Sprintf("[%d,%d)", s.Start, s.End) }
func Coalesce(cuts []Span, n int) ([]Span, error) {
	if n < 0 {
		return nil, fmt.Errorf("negative duration")
	}
	xs := make([]Span, 0, len(cuts))
	for i, s := range cuts {
		if !s.Valid(n) {
			return nil, fmt.Errorf("cut %d out of bounds: %s", i, s)
		}
		if !s.Empty() {
			xs = append(xs, s)
		}
	}
	sort.Slice(xs, func(i, j int) bool {
		if xs[i].Start != xs[j].Start {
			return xs[i].Start < xs[j].Start
		}
		return xs[i].End < xs[j].End
	})
	out := []Span{}
	for _, s := range xs {
		if len(out) > 0 && s.Start < out[len(out)-1].End {
			out[len(out)-1].End = max(out[len(out)-1].End, s.End)
		} else {
			out = append(out, s)
		}
	}
	return out, nil
}
func Complement(xs []Span, n int) []Span {
	out := []Span{}
	p := 0
	for _, s := range xs {
		if p < s.Start {
			out = append(out, Span{p, s.Start})
		}
		p = s.End
	}
	if p < n {
		out = append(out, Span{p, n})
	}
	return out
}
