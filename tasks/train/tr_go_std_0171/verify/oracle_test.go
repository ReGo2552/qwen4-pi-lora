package strippredictor

import (
	"testing"
)

func TestAdditionalDefaultRgb(t *testing.T) {
	input := "{\"Width\":2,\"Channels\":3,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"112233445566\"]}"
	got, err := StripPredictor(input)
	if err != nil {
		t.Fatalf("default RGB: valid input rejected: %v", err)
	}
	want := "112233445566"
	if got != want {
		t.Errorf("default RGB mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSecondRowReset(t *testing.T) {
	input := "{\"Width\":2,\"Channels\":2,\"RowsPerStrip\":2,\"Predictor\":2,\"Strips\":[\"aa100204100105ff\"]}"
	got, err := StripPredictor(input)
	if err != nil {
		t.Fatalf("second row reset: valid input rejected: %v", err)
	}
	want := "aa10ac14/10011500"
	if got != want {
		t.Errorf("second row reset mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalZeroRows(t *testing.T) {
	input := "{\"Width\":1,\"Channels\":1,\"RowsPerStrip\":0,\"Predictor\":1,\"Strips\":[\"ab\"]}"
	got, err := StripPredictor(input)
	if err == nil {
		t.Fatalf("zero rows: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalUnsupportedTag(t *testing.T) {
	input := "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":4,\"Strips\":[\"0102\"]}"
	got, err := StripPredictor(input)
	if err == nil {
		t.Fatalf("unsupported tag: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalPartialTail(t *testing.T) {
	input := "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":2,\"Strips\":[\"aabbcc\"]}"
	got, err := StripPredictor(input)
	if err == nil {
		t.Fatalf("partial tail: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}

func TestKnownFrameExtraction(t *testing.T) {
	r := NewPreviewRoom()
	r.saved["book"] = "030405060708/01020a0bddee"
	for _, tc := range []struct {
		row, col, ch int
		v            byte
	}{{0, 1, 0, 6}, {1, 1, 1, 0xdd}, {1, 1, 2, 0xee}} {
		b, e := r.Sample("book", tc.row, tc.col, tc.ch, 3)
		if e != nil || b != tc.v {
			t.Errorf("%+v => %02x, %v", tc, b, e)
		}
	}
	r.saved["partial"] = "aabbcc"
	if _, e := r.Sample("partial", 0, 0, 0, 2); e == nil {
		t.Error("accepted a partial pixel")
	}
}
