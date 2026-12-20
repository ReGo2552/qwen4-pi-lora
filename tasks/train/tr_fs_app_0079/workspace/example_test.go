package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("abca"); got != "abc" {
		t.Fatalf("example = %q", got)
	}
}
