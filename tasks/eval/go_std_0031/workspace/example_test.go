package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestExampleBreaks(t *testing.T) {
	var w bytes.Buffer
	e := NormalizeBreaks(strings.NewReader("a\r\nb\rc"), &w)
	if e != nil || w.String() != "a\nb\nc" {
		t.Fatalf("%q %v", w.String(), e)
	}
}
