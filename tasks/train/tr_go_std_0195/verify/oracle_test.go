package argumentuses

import (
	"strings"
	"testing"
)

func TestAdditionalGap(t *testing.T) {
	input := "%7$d %2$f"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("gap: valid input rejected: %v", err)
	}
	want := "2:float,7:int"
	if got != want {
		t.Errorf("gap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalZero(t *testing.T) {
	input := "%0$s"
	got, err := ArgumentUses(input)
	if err == nil {
		t.Fatalf("zero: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalBadPrecision(t *testing.T) {
	input := "%.*2$f"
	got, err := ArgumentUses(input)
	if err == nil {
		t.Fatalf("bad precision: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalLiteralOnly(t *testing.T) {
	input := "100%%"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("literal only: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("literal only mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}

func TestSparseArgumentIDsAreSignificant(t *testing.T) {
	r := Inventory{Findings: []FileFinding{{Relative: "a", Kind: "ok", Output: "1:int,4:str"}, {Relative: "b", Kind: "ok", Output: "1:int,3:str"}, {Relative: "c", Kind: "ok", Output: "1:int,4:str"}, {Relative: "d", Kind: "rejected"}}}
	got, e := r.PrintableLike("a")
	if e != nil || strings.Join(got, ",") != "c" {
		t.Fatalf("%q %v", got, e)
	}
	if _, e := r.PrintableLike("d"); e == nil {
		t.Fatal("broken reference accepted")
	}
}
