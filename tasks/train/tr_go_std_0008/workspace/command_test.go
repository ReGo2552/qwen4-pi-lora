package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

func testLabel(i int, raw string) string {
	r := []rune(raw)
	if len(r) > 28 {
		r = r[:28]
	}
	return fmt.Sprintf("%02d/%s", i, string(r))
}
func TestMarkerDepthAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runMarkerDepth(nil, strings.NewReader("(..())"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestMarkerDepthBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "(..())"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runMarkerDepth([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "2" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestMarkerDepthRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runMarkerDepth([]string{"--missing-argument-mode"}, strings.NewReader("(..())"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedMarkerDepthWriter struct{}

func (rejectedMarkerDepthWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMarkerDepthPropagatesOutputFailure(t *testing.T) {
	if err := runMarkerDepth(nil, strings.NewReader("(..())"), rejectedMarkerDepthWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
