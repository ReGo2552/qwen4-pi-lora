package argumentuses

import (
	"testing"
)

func TestSpecHighestIndex(t *testing.T) {
	input := "%999$s!"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("highest index: valid input rejected: %v", err)
	}
	want := "999:str"
	if got != want {
		t.Errorf("highest index mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecStarsFirst(t *testing.T) {
	input := "%*.*f"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("stars first: valid input rejected: %v", err)
	}
	want := "1:int,2:int,3:float"
	if got != want {
		t.Errorf("stars first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecReorderedValues(t *testing.T) {
	input := "%3$*1$.*2$f and %1$d"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("reordered values: valid input rejected: %v", err)
	}
	want := "1:int,2:int,3:float"
	if got != want {
		t.Errorf("reordered values mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEscaped(t *testing.T) {
	input := "%% %10.3s"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("escaped: valid input rejected: %v", err)
	}
	want := "1:str"
	if got != want {
		t.Errorf("escaped mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMixed(t *testing.T) {
	input := "%1$s %s"
	got, err := ArgumentUses(input)
	if err == nil {
		t.Fatalf("mixed: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecTypeConflict(t *testing.T) {
	input := "%1$*1$s"
	got, err := ArgumentUses(input)
	if err == nil {
		t.Fatalf("type conflict: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecWidthAndPrecisionReuseOnePositionalInt(t *testing.T) {
	input := "%2$*1$.*1$f"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("width and precision reuse one positional int: valid input rejected: %v", err)
	}
	want := "1:int,2:float"
	if got != want {
		t.Errorf("width and precision reuse one positional int mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecImplicitWidthThenTwoStringArguments(t *testing.T) {
	input := "%% %*s %s"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("implicit width then two string arguments: valid input rejected: %v", err)
	}
	want := "1:int,2:str,3:str"
	if got != want {
		t.Errorf("implicit width then two string arguments mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFloatReusedAsIntegerWidth(t *testing.T) {
	input := "%1$f %2$*1$s"
	got, err := ArgumentUses(input)
	if err == nil {
		t.Fatalf("float reused as integer width: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecLargestWidthIndexWithAGap(t *testing.T) {
	input := "%7$*999$d"
	got, err := ArgumentUses(input)
	if err != nil {
		t.Fatalf("largest width index with a gap: valid input rejected: %v", err)
	}
	want := "7:int,999:int"
	if got != want {
		t.Errorf("largest width index with a gap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
