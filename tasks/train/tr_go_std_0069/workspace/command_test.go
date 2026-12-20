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
func TestCaptureLabelAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runCaptureLabel(nil, strings.NewReader("{\"Pattern\": \"(?P<w>[A-Z]+)-([0-9]+)\", \"Template\": \"${2}:$w\", \"Text\": \"AB-7 CD-8\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "7:AB" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestCaptureLabelBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"{\"Pattern\": \"(?P<w>[A-Z]+)-([0-9]+)\", \"Template\": \"${2}:$w\", \"Text\": \"AB-7 CD-8\"}", "{\"Pattern\": \"(?P<w>[A-Z]+)-([0-9]+)\", \"Template\": \"${2}:$w\", \"Text\": \"AB-7 CD-8\"}"})
	var output bytes.Buffer
	if err := runCaptureLabel([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "7:AB" || got[1] != "7:AB" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestCaptureLabelRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runCaptureLabel([]string{"--missing-argument-mode"}, strings.NewReader("{\"Pattern\": \"(?P<w>[A-Z]+)-([0-9]+)\", \"Template\": \"${2}:$w\", \"Text\": \"AB-7 CD-8\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedCaptureLabelWriter struct{}

func (rejectedCaptureLabelWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestCaptureLabelPropagatesOutputFailure(t *testing.T) {
	if err := runCaptureLabel(nil, strings.NewReader("{\"Pattern\": \"(?P<w>[A-Z]+)-([0-9]+)\", \"Template\": \"${2}:$w\", \"Text\": \"AB-7 CD-8\"}"), rejectedCaptureLabelWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
