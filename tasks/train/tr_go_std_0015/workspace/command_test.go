package main

import (
	"bytes"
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
func TestJobReceiptAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runJobReceipt(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"respond-async\",\"RETURN=MINIMAL\"]},\"Inspect\":[\"Location\",\"Preference-Applied\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "201|/jobs/7|return=minimal|" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestJobReceiptBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runJobReceipt([]string{"--args", "{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"respond-async\",\"RETURN=MINIMAL\"]},\"Inspect\":[\"Location\",\"Preference-Applied\"]}", "{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"respond-async\",\"RETURN=MINIMAL\"]},\"Inspect\":[\"Location\",\"Preference-Applied\"]}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "201|/jobs/7|return=minimal|"+"\n"+"201|/jobs/7|return=minimal|" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestJobReceiptRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runJobReceipt([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"respond-async\",\"RETURN=MINIMAL\"]},\"Inspect\":[\"Location\",\"Preference-Applied\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedJobReceiptWriter struct{}

func (rejectedJobReceiptWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestJobReceiptPropagatesOutputFailure(t *testing.T) {
	if err := runJobReceipt(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Headers\":{\"Prefer\":[\"respond-async\",\"RETURN=MINIMAL\"]},\"Inspect\":[\"Location\",\"Preference-Applied\"]}"), rejectedJobReceiptWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
