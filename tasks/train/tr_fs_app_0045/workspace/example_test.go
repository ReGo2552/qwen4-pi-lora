package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2(34)*2"); got != "16" {
		t.Fatalf("example = %q", got)
	}
}
