package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery(" 01"); got != "3:8" {
		t.Fatalf("example = %q", got)
	}
}
