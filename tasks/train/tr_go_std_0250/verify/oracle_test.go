package tabstoppanel

import (
	"testing"
)

func TestAdditionalClearCurrent(t *testing.T) {
	input := "18\nAT 8\nCLR\nAT 0\nHT\nHT"
	got, err := TabStopPanel(input)
	if err != nil {
		t.Fatalf("clear current: valid input rejected: %v", err)
	}
	want := "16,17"
	if got != want {
		t.Errorf("clear current mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalManualEdgeStop(t *testing.T) {
	input := "9\nAT 0\nSET\nAT 8\nCBT\nHT"
	got, err := TabStopPanel(input)
	if err != nil {
		t.Fatalf("manual edge stop: valid input rejected: %v", err)
	}
	want := "0,8"
	if got != want {
		t.Errorf("manual edge stop mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNegativeSize(t *testing.T) {
	input := "0"
	got, err := TabStopPanel(input)
	if err == nil {
		t.Fatalf("negative size: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
