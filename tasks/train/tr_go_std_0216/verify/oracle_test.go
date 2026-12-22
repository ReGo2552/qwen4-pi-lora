package redirectreceipt

import (
	"testing"
)

func TestAdditionalEmptyChain(t *testing.T) {
	input := "0 0"
	got, err := RedirectReceipt(input)
	if err != nil {
		t.Fatalf("empty chain: valid input rejected: %v", err)
	}
	want := "200 done:0 1"
	if got != want {
		t.Errorf("empty chain mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalLongChain(t *testing.T) {
	input := "8 3"
	got, err := RedirectReceipt(input)
	if err != nil {
		t.Fatalf("long chain: valid input rejected: %v", err)
	}
	want := "302 hop:3 4"
	if got != want {
		t.Errorf("long chain mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMissingField(t *testing.T) {
	input := "2"
	got, err := RedirectReceipt(input)
	if err == nil {
		t.Fatalf("missing field: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
