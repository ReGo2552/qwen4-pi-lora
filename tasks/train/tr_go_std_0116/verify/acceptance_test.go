package dbaseliverows

import (
	"testing"
)

func TestExtraBlankNumeric(t *testing.T) {
	input := "CNT\nAwAAAAEAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADSB4ICAgICAgGg=="
	got, err := DbaseLiveRows(input)
	if err != nil {
		t.Fatalf("blank numeric: %v", err)
	}
	const expected = "[[\"\"]]"
	if got != expected {
		t.Errorf("blank numeric: got %q; want %q", got, expected)
	}
}

func TestExtraBadNumeric(t *testing.T) {
	input := "CNT\nAwAAAAEAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADSB4ICAgMmEgGg=="
	got, err := DbaseLiveRows(input)
	if err == nil {
		t.Fatalf("invalid bad numeric: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraBadHeader(t *testing.T) {
	input := "NAME\nQQ=="
	got, err := DbaseLiveRows(input)
	if err == nil {
		t.Fatalf("invalid bad header: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNegativeZero(t *testing.T) {
	input := "CNT\nAwAAAAEAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADSBYICAgLTAgGg=="
	got, err := DbaseLiveRows(input)
	if err != nil {
		t.Fatalf("negative zero: %v", err)
	}
	const expected = "[[\"0\"]]"
	if got != expected {
		t.Errorf("negative zero: got %q; want %q", got, expected)
	}
}
