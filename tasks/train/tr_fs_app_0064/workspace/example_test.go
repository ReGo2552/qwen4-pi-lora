package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("2 3 3\nBRRB"); got != "BR" {
		t.Fatalf("example = %q", got)
	}
}
