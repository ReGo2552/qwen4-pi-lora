package captionpool

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

type review struct {
	accepted []string
	rejected []int
}

func reviewLines(input []string) review {
	results := Process(input, 1, func(s string) (string, error) {
		text := strings.TrimSpace(s)
		if text == "" {
			return "(blank)", errors.New("empty caption")
		}
		return strings.ToUpper(text), nil
	})
	var r review
	for i, res := range results {
		if res.Err != nil {
			r.rejected = append(r.rejected, i)
			continue
		}
		r.accepted = append(r.accepted, res.Text)
	}
	return r
}
func TestReviewWorkflow(t *testing.T) {
	cases := []struct {
		lines []string
		want  review
	}{
		{[]string{"welcome", " lunch ", " "}, review{[]string{"WELCOME", "LUNCH"}, []int{2}}},
		{[]string{"", "first", ""}, review{[]string{"FIRST"}, []int{0, 2}}},
		{nil, review{}},
	}
	for _, c := range cases {
		got := reviewLines(c.lines)
		if !slices.Equal(got.accepted, c.want.accepted) || !slices.Equal(got.rejected, c.want.rejected) {
			t.Errorf("review %q = %+v want %+v", c.lines, got, c.want)
		}
	}
}
