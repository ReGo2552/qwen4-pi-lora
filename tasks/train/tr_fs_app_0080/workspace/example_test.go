package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("12\n34"); got != "8" {
		t.Fatalf("example = %q", got)
	}
}
