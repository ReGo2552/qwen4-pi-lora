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
func TestSheetLocationAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runSheetLocation(nil, strings.NewReader("{\"Path\":\"/map?scale=2\",\"Inspect\":[\"Content-Location\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "200|/map.svg?scale=2|svg:2" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestSheetLocationBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"{\"Path\":\"/map?scale=2\",\"Inspect\":[\"Content-Location\"]}", "{\"Path\":\"/map?scale=2\",\"Inspect\":[\"Content-Location\"]}"})
	var output bytes.Buffer
	if err := runSheetLocation([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "200|/map.svg?scale=2|svg:2" || got[1] != "200|/map.svg?scale=2|svg:2" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestSheetLocationRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runSheetLocation([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/map?scale=2\",\"Inspect\":[\"Content-Location\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedSheetLocationWriter struct{}

func (rejectedSheetLocationWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSheetLocationPropagatesOutputFailure(t *testing.T) {
	if err := runSheetLocation(nil, strings.NewReader("{\"Path\":\"/map?scale=2\",\"Inspect\":[\"Content-Location\"]}"), rejectedSheetLocationWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
