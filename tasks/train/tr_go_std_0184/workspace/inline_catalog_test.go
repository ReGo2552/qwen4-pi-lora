package inlinecatalog

import (
	"testing"
)

func TestSpecBlank(t *testing.T) {
	input := "<xliff><trans-unit id=\"u\"><source>old</source><target/></trans-unit></xliff>"
	got, err := InlineCatalog(input)
	if err != nil {
		t.Fatalf("blank: valid input rejected: %v", err)
	}
	want := "u="
	if got != want {
		t.Errorf("blank mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAbsent(t *testing.T) {
	input := "<xliff><trans-unit id=\"u\"><source>keep &amp; go</source></trans-unit></xliff>"
	got, err := InlineCatalog(input)
	if err != nil {
		t.Fatalf("absent: valid input rejected: %v", err)
	}
	want := "u=keep & go"
	if got != want {
		t.Errorf("absent mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecReordered(t *testing.T) {
	input := "<xliff><trans-unit id=\"u\"><source><ph id=\"A\"/> + <ph id=\"B\"/></source><target><ph id=\"B\"/> et <ph id=\"A\"/></target></trans-unit></xliff>"
	got, err := InlineCatalog(input)
	if err != nil {
		t.Fatalf("reordered: valid input rejected: %v", err)
	}
	want := "u={B} et {A}"
	if got != want {
		t.Errorf("reordered mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLostCopy(t *testing.T) {
	input := "<xliff><trans-unit id=\"u\"><source><ph id=\"a\"/><ph id=\"a\"/></source><target><ph id=\"a\"/></target></trans-unit></xliff>"
	got, err := InlineCatalog(input)
	if err == nil {
		t.Fatalf("lost copy: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecForeignTag(t *testing.T) {
	input := "<xliff><trans-unit id=\"u\"><source><b>word</b></source></trans-unit></xliff>"
	got, err := InlineCatalog(input)
	if err == nil {
		t.Fatalf("foreign tag: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecTwoWords(t *testing.T) {
	input := "<xliff><trans-unit id=\"u\"><source>A B</source><target>B A</target></trans-unit></xliff>"
	got, err := InlineCatalog(input)
	if err != nil {
		t.Fatalf("two words: valid input rejected: %v", err)
	}
	want := "u=B A"
	if got != want {
		t.Errorf("two words mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
