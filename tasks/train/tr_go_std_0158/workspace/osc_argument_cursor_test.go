package oscargumentcursor

import (
	"testing"
)

func TestRegularSignedArgument(t *testing.T) {
	input := "2f7800002c690000ffffffff"
	got, err := OscArgumentCursor(input)
	if err != nil {
		t.Fatalf("signed argument: %v", err)
	}
	const expected = "[\"/x\",-1]"
	if got != expected {
		t.Errorf("signed argument: got %q; want %q", got, expected)
	}
}

func TestRegularZeroByteFlags(t *testing.T) {
	input := "2f6f6e002c544600"
	got, err := OscArgumentCursor(input)
	if err != nil {
		t.Fatalf("zero-byte flags: %v", err)
	}
	const expected = "[\"/on\",true,false]"
	if got != expected {
		t.Errorf("zero-byte flags: got %q; want %q", got, expected)
	}
}

func TestRegularNonzeroPadding(t *testing.T) {
	input := "2f7800612c000000"
	got, err := OscArgumentCursor(input)
	if err == nil {
		t.Fatalf("invalid nonzero padding: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
