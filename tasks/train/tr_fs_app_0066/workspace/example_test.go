package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("4 3\n1 2\n2 4"); got != "1" {
		t.Fatalf("example = %q", got)
	}
}
