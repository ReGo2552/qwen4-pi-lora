package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("A B C D\nD B A C"); got != "4" {
		t.Fatalf("example = %q", got)
	}
}
