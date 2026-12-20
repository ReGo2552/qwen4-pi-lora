package dbaseliverows

import (
	"testing"
)

func TestRegularProjectionAndSpaces(t *testing.T) {
	input := "CNT,NAME,CNT\nAwAAAAEAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADSAgQSAgMDA3Gg=="
	got, err := DbaseLiveRows(input)
	if err != nil {
		t.Fatalf("projection and spaces: %v", err)
	}
	const expected = "[[\"7\",\" A\",\"7\"]]"
	if got != expected {
		t.Errorf("projection and spaces: got %q; want %q", got, expected)
	}
}

func TestRegularDeletedGarbage(t *testing.T) {
	input := "CNT\nAwAAAAIAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADSp4ICAgaGV5IHkgICAtMiAa"
	got, err := DbaseLiveRows(input)
	if err != nil {
		t.Fatalf("deleted garbage: %v", err)
	}
	const expected = "[[\"-2\"]]"
	if got != expected {
		t.Errorf("deleted garbage: got %q; want %q", got, expected)
	}
}

func TestRegularZeroRows(t *testing.T) {
	input := "NAME\nAwAAAAAAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADRo="
	got, err := DbaseLiveRows(input)
	if err != nil {
		t.Fatalf("zero rows: %v", err)
	}
	const expected = "[]"
	if got != expected {
		t.Errorf("zero rows: got %q; want %q", got, expected)
	}
}

func TestRegularNotAField(t *testing.T) {
	input := "Z\nAwAAAAAAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADRo="
	got, err := DbaseLiveRows(input)
	if err == nil {
		t.Fatalf("invalid not a field: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
