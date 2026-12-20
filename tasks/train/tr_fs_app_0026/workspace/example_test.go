package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2:1\nbad\n2:3\n3:4"); got != "2:1\n~:3\n3:4" {
		t.Fatalf("example = %q", got)
	}
}
