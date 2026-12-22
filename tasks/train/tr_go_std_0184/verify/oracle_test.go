package inlinecatalog

import (
	"testing"
)

func TestAdditionalDifferentId(t *testing.T) {
	input := "<u><trans-unit id=\"t\"><source><ph id=\"x\"/></source><target><ph id=\"y\"/></target></trans-unit></u>"
	got, err := InlineCatalog(input)
	if err == nil {
		t.Fatalf("different ID: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTwoEmpty(t *testing.T) {
	input := "<u><trans-unit id=\"1\"><source>S</source><target/></trans-unit><trans-unit id=\"2\"><source>T</source></trans-unit></u>"
	got, err := InlineCatalog(input)
	if err != nil {
		t.Fatalf("two empty: valid input rejected: %v", err)
	}
	want := "1=\n2=T"
	if got != want {
		t.Errorf("two empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNoSource(t *testing.T) {
	input := "<u><trans-unit id=\"X\"/></u>"
	got, err := InlineCatalog(input)
	if err == nil {
		t.Fatalf("no source: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
