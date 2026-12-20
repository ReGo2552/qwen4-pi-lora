package finalstatusobserver

import (
	"testing"
)

func TestExtraContinueAlone(t *testing.T) {
	input := "100"
	got, err := FinalStatusObserver(input)
	if err != nil {
		t.Fatalf("continue alone: %v", err)
	}
	const expected = "1:200"
	if got != expected {
		t.Errorf("continue alone: got %q; want %q", got, expected)
	}
}

func TestExtraImplicitBody(t *testing.T) {
	input := "103 body 404"
	got, err := FinalStatusObserver(input)
	if err != nil {
		t.Fatalf("implicit body: %v", err)
	}
	const expected = "1:200"
	if got != expected {
		t.Errorf("implicit body: got %q; want %q", got, expected)
	}
}

func TestExtraDoubleFinal(t *testing.T) {
	input := "201 403"
	got, err := FinalStatusObserver(input)
	if err != nil {
		t.Fatalf("double final: %v", err)
	}
	const expected = "1:201"
	if got != expected {
		t.Errorf("double final: got %q; want %q", got, expected)
	}
}
