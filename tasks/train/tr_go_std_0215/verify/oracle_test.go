package propstatquilt

import (
	"testing"
)

func TestAdditionalReplaceFirst(t *testing.T) {
	input := "<r xmlns:t=\"t\"><propstat><status>H 200</status><prop><t:a>1</t:a><b>Y</b><t:a>3</t:a></prop></propstat></r>"
	got, err := PropstatQuilt(input)
	if err != nil {
		t.Fatalf("replace first: valid input rejected: %v", err)
	}
	want := "{t}a=3\n{}b=Y"
	if got != want {
		t.Errorf("replace first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNoRecords(t *testing.T) {
	input := "<r/>"
	got, err := PropstatQuilt(input)
	if err != nil {
		t.Fatalf("no records: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("no records mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNonNumeric(t *testing.T) {
	input := "<r><propstat><status>HTTP fail</status></propstat></r>"
	got, err := PropstatQuilt(input)
	if err == nil {
		t.Fatalf("non numeric: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
