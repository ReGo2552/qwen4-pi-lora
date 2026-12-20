package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("0223\n1000"); got != "2 4\n1" {
		t.Fatalf("example = %q", got)
	}
}
