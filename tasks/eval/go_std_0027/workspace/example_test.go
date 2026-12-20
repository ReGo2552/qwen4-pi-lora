package main

import (
	"strings"
	"testing"
)

func TestExampleDisplay(t *testing.T) {
	got, e := ResolveDisplay([]string{"-title=Preview"}, strings.NewReader("{\"columns\":110}"))
	if e != nil || got != (Display{true, 110, "Preview"}) {
		t.Fatalf("%+v %v", got, e)
	}
}
