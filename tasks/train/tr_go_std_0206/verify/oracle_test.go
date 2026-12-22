package timelinerepeat

import (
	"bytes"
	"strings"
	"testing"
)

func TestAdditionalOneRepeat(t *testing.T) {
	input := "{\"End\":9,\"StartNumber\":8,\"Timeline\":[{\"D\":3,\"R\":-1},{\"T\":3,\"D\":3,\"R\":1}]}"
	got, err := TimelineRepeat(input)
	if err != nil {
		t.Fatalf("one repeat: valid input rejected: %v", err)
	}
	want := "8@0+3,9@3+3,10@6+3"
	if got != want {
		t.Errorf("one repeat mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOverlap(t *testing.T) {
	input := "{\"End\":3,\"StartNumber\":1,\"Timeline\":[{\"T\":0,\"D\":3,\"R\":0},{\"T\":1,\"D\":1,\"R\":0}]}"
	got, err := TimelineRepeat(input)
	if err == nil {
		t.Fatalf("overlap: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalEmptyManifest(t *testing.T) {
	input := "{\"End\":0,\"StartNumber\":0,\"Timeline\":[]}"
	got, err := TimelineRepeat(input)
	if err != nil {
		t.Fatalf("empty manifest: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty manifest mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}

func TestCoverageMixedReceiptTypes(t *testing.T) {
	r := []ItemResult{{Report: "8@2+3,9@5+1,10@9+1"}, {Diagnostic: "bad manifest"}}
	var b bytes.Buffer
	if e := exportCoverage(&b, r); e != nil {
		t.Fatal(e)
	}
	if s := strings.TrimSpace(b.String()); s != "[[[2,6],[9,10]],null]" {
		t.Fatalf("gaps: %s", s)
	}
}
