package mboxrdbodyunquote

import (
	"testing"
)

func TestRegularNestedQuote(t *testing.T) {
	input := ">>From visitor\n>From host"
	got, err := MboxrdBodyUnquote(input)
	if err != nil {
		t.Fatalf("nested quote: %v", err)
	}
	const expected = ">From visitor\nFrom host"
	if got != expected {
		t.Errorf("nested quote: got %q; want %q", got, expected)
	}
}

func TestRegularNotDelimiter(t *testing.T) {
	input := ">Fromage\n> From X"
	got, err := MboxrdBodyUnquote(input)
	if err != nil {
		t.Fatalf("not delimiter: %v", err)
	}
	const expected = ">Fromage\n> From X"
	if got != expected {
		t.Errorf("not delimiter: got %q; want %q", got, expected)
	}
}

func TestRegularAlreadyUnquoted(t *testing.T) {
	input := "From Ada\r\n"
	got, err := MboxrdBodyUnquote(input)
	if err != nil {
		t.Fatalf("already unquoted: %v", err)
	}
	const expected = "From Ada\r\n"
	if got != expected {
		t.Errorf("already unquoted: got %q; want %q", got, expected)
	}
}
