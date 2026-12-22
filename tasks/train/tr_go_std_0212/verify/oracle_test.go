package doubleheightcells

import (
	"testing"
)

func TestAdditionalShowAgain(t *testing.T) {
	input := "{\"Width\":4,\"Rows\":[[\"HIDE\",\"A\",\"SHOW\",\"Z\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("show again: valid input rejected: %v", err)
	}
	want := "...Z"
	if got != want {
		t.Errorf("show again mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNormalClears(t *testing.T) {
	input := "{\"Width\":4,\"Rows\":[[\"DH\",\"J\",\"SH\",\"K\"],[\".\",\".\",\".\",\".\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("normal clears: valid input rejected: %v", err)
	}
	want := ".J.K\n.j.."
	if got != want {
		t.Errorf("normal clears mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalLowerRowOccupied(t *testing.T) {
	input := "{\"Width\":3,\"Rows\":[[\"DH\",\"A\",\"A\"],[\"DH\",\"B\",\"B\"],[\"Z\",\"Z\",\"Z\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("lower row occupied: valid input rejected: %v", err)
	}
	want := ".AA\n.aa\nZZZ"
	if got != want {
		t.Errorf("lower row occupied mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
