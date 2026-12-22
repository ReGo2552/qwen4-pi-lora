package listordinals

import (
	"testing"
)

func TestAdditionalNestedReversed(t *testing.T) {
	input := "{\"Reversed\":false,\"Start\":1,\"Items\":[{\"Child\":{\"Reversed\":true,\"Start\":null,\"Items\":[{\"Value\":4},{}]}},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("nested reversed: valid input rejected: %v", err)
	}
	want := "1 1.4 1.3 2"
	if got != want {
		t.Errorf("nested reversed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalZeroReversed(t *testing.T) {
	input := "{\"Reversed\":true,\"Start\":0,\"Items\":[{},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("zero reversed: valid input rejected: %v", err)
	}
	want := "0 -1"
	if got != want {
		t.Errorf("zero reversed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalInvalidStart(t *testing.T) {
	input := "{\"Reversed\":true,\"Start\":1000001,\"Items\":[]}"
	got, err := ListOrdinals(input)
	if err == nil {
		t.Fatalf("invalid start: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
