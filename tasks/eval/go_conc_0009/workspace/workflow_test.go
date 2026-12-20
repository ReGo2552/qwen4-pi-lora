package captionpipe

import (
	"context"
	"slices"
	"testing"
)

type captionAudit struct {
	input, delivered int
	lines            []string
}

func capture(ctx context.Context, raw []string) (captionAudit, error) {
	src := make(chan string, len(raw))
	dst := make(chan string, len(raw))
	for _, line := range raw {
		src <- line
	}
	close(src)
	n, err := Pump(ctx, src, dst)
	// Producer owns dst and can append later; the audit drains only completed sends.
	report := captionAudit{input: len(raw), delivered: n}
	for range n {
		report.lines = append(report.lines, <-dst)
	}
	return report, err
}
func TestMatineeTranscript(t *testing.T) {
	cases := []struct{ raw, expected []string }{
		{[]string{"  foyer\t", "   ", "\tshowtime", "intermission ", ""}, []string{"foyer", "showtime", "intermission"}},
		{[]string{"nospace", "two words"}, []string{"nospace", "two words"}},
		{[]string{"\r", "\t", " "}, nil},
		{nil, nil},
	}
	for _, c := range cases {
		r, e := capture(context.Background(), c.raw)
		if e != nil || r.input != len(c.raw) || r.delivered != len(c.expected) || !slices.Equal(r.lines, c.expected) {
			t.Errorf("%q => %+v %v", c.raw, r, e)
		}
	}
}
func TestNormalizedCaptionIsIdempotent(t *testing.T) {
	for _, x := range []string{"  a b\t", "", "Окно", "  "} {
		a, keep := Normalize(x)
		b, again := Normalize(a)
		if a != b || keep != again {
			t.Errorf("%q normalized inconsistently", x)
		}
	}
}
