package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("1\n1 2 5\n2 3 6"); got != "3" {
		t.Fatalf("example = %q", got)
	}
}
