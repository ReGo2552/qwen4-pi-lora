package coveredcells

import (
	"bytes"
	"fmt"
	"testing"
)

func TestAdditionalEmptyRowDefault(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":0,\"Cells\":[]}]}"
	got, err := CoveredCells(input)
	if err != nil {
		t.Fatalf("empty row default: valid input rejected: %v", err)
	}
	want := "[[]]"
	if got != want {
		t.Errorf("empty row default mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnsatisfiedSpan(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":1,\"Cells\":[{\"Value\":\"x\",\"Repeat\":1,\"Span\":2,\"Covered\":false},{\"Value\":\"y\",\"Repeat\":1,\"Span\":0,\"Covered\":false}]}]}"
	got, err := CoveredCells(input)
	if err == nil {
		t.Fatalf("unsatisfied span: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalMergedRepeated(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":2,\"Cells\":[{\"Value\":\"Q\",\"Repeat\":1,\"Span\":2,\"Covered\":false},{\"Value\":\"\",\"Repeat\":1,\"Span\":0,\"Covered\":true}]}]}"
	got, err := CoveredCells(input)
	if err != nil {
		t.Fatalf("merged repeated: valid input rejected: %v", err)
	}
	want := "[[\"Q\",\"\"],[\"Q\",\"\"]]"
	if got != want {
		t.Errorf("merged repeated mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}

func TestCSVColumnCountAndWriterFailure(t *testing.T) {
	inv := Inventory{Findings: []FileFinding{{Relative: "m", Kind: "ok", Output: "[[\"x\",\"\",\"\"],[\"a,b\",\"q\"]]"}}}
	var dst bytes.Buffer
	if e := inv.WriteColumnCSV("m", &dst); e != nil {
		t.Fatal(e)
	}
	if dst.String() != "x,,\n\"a,b\",q\n" {
		t.Fatalf("rows: %q", dst.String())
	}
	if e := inv.WriteColumnCSV("m", brokenDestination{fmt.Errorf("sink stopped")}); e == nil {
		t.Fatal("failed sink was accepted")
	}
}
