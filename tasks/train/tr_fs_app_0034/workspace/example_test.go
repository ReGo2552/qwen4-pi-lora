package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("α[()]"); got != "depth:2" {
		t.Fatalf("example = %q", got)
	}
	if got := runQuery("α[(])"); got != "mismatch@4" {
		t.Fatalf("mismatched close = %q", got)
	}
}
