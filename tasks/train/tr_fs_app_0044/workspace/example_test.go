package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("a?a\nabaca"); got != "0 2" {
		t.Fatalf("example = %q", got)
	}
}
