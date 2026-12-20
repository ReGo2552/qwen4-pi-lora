package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 3"); got != "X.ABA." {
		t.Fatalf("example = %q", got)
	}
}
