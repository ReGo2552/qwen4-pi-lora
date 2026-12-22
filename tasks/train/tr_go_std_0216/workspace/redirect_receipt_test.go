package redirectreceipt

import (
	"testing"
)

func TestSpecNoFollows(t *testing.T) {
	input := "3 0"
	got, err := RedirectReceipt(input)
	if err != nil {
		t.Fatalf("no follows: valid input rejected: %v", err)
	}
	want := "302 hop:0 1"
	if got != want {
		t.Errorf("no follows mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOneFollow(t *testing.T) {
	input := "3 1"
	got, err := RedirectReceipt(input)
	if err != nil {
		t.Fatalf("one follow: valid input rejected: %v", err)
	}
	want := "302 hop:1 2"
	if got != want {
		t.Errorf("one follow mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAllFollowed(t *testing.T) {
	input := "2 2"
	got, err := RedirectReceipt(input)
	if err != nil {
		t.Fatalf("all followed: valid input rejected: %v", err)
	}
	want := "200 done:2 3"
	if got != want {
		t.Errorf("all followed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadBudget(t *testing.T) {
	input := "1 -1"
	got, err := RedirectReceipt(input)
	if err == nil {
		t.Fatalf("bad budget: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
