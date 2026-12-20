package chunkflushadapter

import (
	"testing"
)

func TestExtraWriteAbort(t *testing.T) {
	input := "write-error|q,z"
	got, err := ChunkFlushAdapter(input)
	if err != nil {
		t.Fatalf("write abort: %v", err)
	}
	const expected = "\"\"/0/write"
	if got != expected {
		t.Errorf("write abort: got %q; want %q", got, expected)
	}
}

func TestExtraOneEmptyRow(t *testing.T) {
	input := "ok|"
	got, err := ChunkFlushAdapter(input)
	if err != nil {
		t.Fatalf("one empty row: %v", err)
	}
	const expected = "\"\\n\"/1/ok"
	if got != expected {
		t.Errorf("one empty row: got %q; want %q", got, expected)
	}
}

func TestExtraShortAfterBlank(t *testing.T) {
	input := "short|,uv"
	got, err := ChunkFlushAdapter(input)
	if err != nil {
		t.Fatalf("short after blank: %v", err)
	}
	const expected = "\"\\nu\"/1/short"
	if got != expected {
		t.Errorf("short after blank: got %q; want %q", got, expected)
	}
}
