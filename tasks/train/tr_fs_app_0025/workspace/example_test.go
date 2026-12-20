package main

import "testing"

func TestPublishedExample(t *testing.T) {
	if got := runQuery("Cb4"); got != "59" {
		t.Fatalf("example = %q", got)
	}
}
