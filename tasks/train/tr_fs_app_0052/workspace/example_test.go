package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("NNNN"); got != "SBNT" {
		t.Fatalf("example = %q", got)
	}
}
