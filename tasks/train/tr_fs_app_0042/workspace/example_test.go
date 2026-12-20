package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("0 2\n2 3\n3 1"); got != "14" {
		t.Fatalf("example = %q", got)
	}
}
