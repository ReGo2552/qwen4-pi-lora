package spinepaths

import (
	"testing"
)

func TestSpecExchange(t *testing.T) {
	input := "A\tB\tC\n*x\t.\t*x"
	got, err := SpinePaths(input)
	if err != nil {
		t.Fatalf("exchange: valid input rejected: %v", err)
	}
	want := "C,B,A"
	if got != want {
		t.Errorf("exchange mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSplitThenJoin(t *testing.T) {
	input := "A\tB\n*^\t.\n*v\t*v\t."
	got, err := SpinePaths(input)
	if err != nil {
		t.Fatalf("split then join: valid input rejected: %v", err)
	}
	want := "Aa,Ab,B\nAa+Ab,B"
	if got != want {
		t.Errorf("split then join mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDropAll(t *testing.T) {
	input := "A\tB\n*-\t*-"
	got, err := SpinePaths(input)
	if err != nil {
		t.Fatalf("drop all: valid input rejected: %v", err)
	}
	want := "-"
	if got != want {
		t.Errorf("drop all mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecExchangeAndSplit(t *testing.T) {
	input := "A\tB\tC\n*x\t*^\t*x"
	got, err := SpinePaths(input)
	if err != nil {
		t.Fatalf("exchange and split: valid input rejected: %v", err)
	}
	want := "C,Ba,Bb,A"
	if got != want {
		t.Errorf("exchange and split mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLonelyJoin(t *testing.T) {
	input := "A\tB\n*v\t."
	got, err := SpinePaths(input)
	if err == nil {
		t.Fatalf("lonely join: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecUnpairedExchange(t *testing.T) {
	input := "A\tB\n*x\t."
	got, err := SpinePaths(input)
	if err == nil {
		t.Fatalf("unpaired exchange: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecExchangeAcrossASimultaneousJoin(t *testing.T) {
	input := "A\tB\tC\tD\n*x\t*v\t*v\t*x"
	got, err := SpinePaths(input)
	if err != nil {
		t.Fatalf("exchange across a simultaneous join: valid input rejected: %v", err)
	}
	want := "D,B+C,A"
	if got != want {
		t.Errorf("exchange across a simultaneous join mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSplitOneAndTerminateItsNeighbor(t *testing.T) {
	input := "A\tB\n*^\t*-\n.\t*^"
	got, err := SpinePaths(input)
	if err != nil {
		t.Fatalf("split one and terminate its neighbor: valid input rejected: %v", err)
	}
	want := "Aa,Ab\nAa,Aba,Abb"
	if got != want {
		t.Errorf("split one and terminate its neighbor mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInputAfterAllSpinesTerminate(t *testing.T) {
	input := "X\n*-\n."
	got, err := SpinePaths(input)
	if err == nil {
		t.Fatalf("input after all spines terminate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
