package sgrspanledger

import (
	"testing"
)

func TestExtraEmptyMiddle(t *testing.T) {
	input := "\u001b[1;;32mq"
	got, err := SgrSpanLedger(input)
	if err != nil {
		t.Fatalf("empty middle: %v", err)
	}
	const expected = "0,0,2:q"
	if got != expected {
		t.Errorf("empty middle: got %q; want %q", got, expected)
	}
}

func TestExtraUnicode(t *testing.T) {
	input := "\u001b[3mёж\u001b[23m!"
	got, err := SgrSpanLedger(input)
	if err != nil {
		t.Fatalf("unicode: %v", err)
	}
	const expected = "0,1,-:ёж\n0,0,-:!"
	if got != expected {
		t.Errorf("unicode: got %q; want %q", got, expected)
	}
}

func TestExtraDangling(t *testing.T) {
	input := "ok\u001b["
	got, err := SgrSpanLedger(input)
	if err == nil {
		t.Fatalf("invalid dangling: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNothingStyled(t *testing.T) {
	input := "\u001b[39m"
	got, err := SgrSpanLedger(input)
	if err != nil {
		t.Fatalf("nothing styled: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("nothing styled: got %q; want %q", got, expected)
	}
}
