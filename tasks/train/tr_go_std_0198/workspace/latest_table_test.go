package latesttable

import (
	"testing"
)

func TestSpecQualifiedSpacing(t *testing.T) {
	input := "[[fruit]]\n[[fruit . rate]]\nx = \"a\""
	got, err := LatestTable(input)
	if err != nil {
		t.Fatalf("qualified spacing: valid input rejected: %v", err)
	}
	want := "fruit[0].rate[0].x=a"
	if got != want {
		t.Errorf("qualified spacing mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLocalNumbering(t *testing.T) {
	input := "[[p]]\n[[p.k]]\na=\"1\"\n[[p]]\n[[p.k]]\na=\"2\""
	got, err := LatestTable(input)
	if err != nil {
		t.Fatalf("local numbering: valid input rejected: %v", err)
	}
	want := "p[0].k[0].a=1\np[1].k[0].a=2"
	if got != want {
		t.Errorf("local numbering mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNewSiblings(t *testing.T) {
	input := "[[p]]\n[[p.k]]\n[[p.k]]\nx=\"a=b\""
	got, err := LatestTable(input)
	if err != nil {
		t.Fatalf("new siblings: valid input rejected: %v", err)
	}
	want := "p[0].k[1].x=a=b"
	if got != want {
		t.Errorf("new siblings mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyFile(t *testing.T) {
	input := "# no values"
	got, err := LatestTable(input)
	if err != nil {
		t.Fatalf("empty file: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDuplicate(t *testing.T) {
	input := "[[p]]\nx=\"A\"\nx=\"B\""
	got, err := LatestTable(input)
	if err == nil {
		t.Fatalf("duplicate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecOrphan(t *testing.T) {
	input := "[[p.k]]"
	got, err := LatestTable(input)
	if err == nil {
		t.Fatalf("orphan: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecStringsContainingSeparatorsAndEscapedQuotes(t *testing.T) {
	input := "[[p]]\nx = \"a=\\\"b\\\"\""
	got, err := LatestTable(input)
	if err != nil {
		t.Fatalf("strings containing separators and escaped quotes: valid input rejected: %v", err)
	}
	want := "p[0].x=a=\"b\""
	if got != want {
		t.Errorf("strings containing separators and escaped quotes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSameFieldNameOnSuccessiveChildInstances(t *testing.T) {
	input := "[[m]]\n[[m.x]]\na=\"c\"\n[[m.x]]\na=\"d\""
	got, err := LatestTable(input)
	if err != nil {
		t.Fatalf("same field name on successive child instances: valid input rejected: %v", err)
	}
	want := "m[0].x[0].a=c\nm[0].x[1].a=d"
	if got != want {
		t.Errorf("same field name on successive child instances mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnknownParentAfterValidTable(t *testing.T) {
	input := "[[x]]\n[[y.child]]"
	got, err := LatestTable(input)
	if err == nil {
		t.Fatalf("unknown parent after valid table: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
