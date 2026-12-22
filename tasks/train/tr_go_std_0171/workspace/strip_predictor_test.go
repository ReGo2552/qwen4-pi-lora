package strippredictor

import (
	"testing"
)

func TestSpecMissingPredictor(t *testing.T) {
	input := "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}"
	got, err := StripPredictor(input)
	if err != nil {
		t.Fatalf("missing predictor: valid input rejected: %v", err)
	}
	want := "1020"
	if got != want {
		t.Errorf("missing predictor mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTwoIndependentScanlines(t *testing.T) {
	input := "{\"Width\":3,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":2,\"Strips\":[\"050102060201\"]}"
	got, err := StripPredictor(input)
	if err != nil {
		t.Fatalf("two independent scanlines: valid input rejected: %v", err)
	}
	want := "050608/060809"
	if got != want {
		t.Errorf("two independent scanlines mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTwoChannelWrap(t *testing.T) {
	input := "{\"Width\":2,\"Channels\":2,\"RowsPerStrip\":1,\"Predictor\":2,\"Strips\":[\"fe01ff03\"]}"
	got, err := StripPredictor(input)
	if err != nil {
		t.Fatalf("two channel wrap: valid input rejected: %v", err)
	}
	want := "fe01fd04"
	if got != want {
		t.Errorf("two channel wrap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLastStripShort(t *testing.T) {
	input := "{\"Width\":1,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":1,\"Strips\":[\"aabb\",\"cc\"]}"
	got, err := StripPredictor(input)
	if err != nil {
		t.Fatalf("last strip short: valid input rejected: %v", err)
	}
	want := "aa/bb/cc"
	if got != want {
		t.Errorf("last strip short mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecShortMiddleStrip(t *testing.T) {
	input := "{\"Width\":1,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":1,\"Strips\":[\"ff\",\"ab\"]}"
	got, err := StripPredictor(input)
	if err == nil {
		t.Fatalf("short middle strip: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBrokenHex(t *testing.T) {
	input := "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":2,\"Strips\":[\"2x\"]}"
	got, err := StripPredictor(input)
	if err == nil {
		t.Fatalf("broken hex: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
