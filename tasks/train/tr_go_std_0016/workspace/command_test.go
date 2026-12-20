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
func TestBrightSampleAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runBrightSample(nil, strings.NewReader("P3 2 1 4 0 2 0 1 0 1"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0,0" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestBrightSampleBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "P3 2 1 4 0 2 0 1 0 1"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runBrightSample([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "0,0" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestBrightSampleRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runBrightSample([]string{"--missing-argument-mode"}, strings.NewReader("P3 2 1 4 0 2 0 1 0 1"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedBrightSampleWriter struct{}

func (rejectedBrightSampleWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestBrightSamplePropagatesOutputFailure(t *testing.T) {
	if err := runBrightSample(nil, strings.NewReader("P3 2 1 4 0 2 0 1 0 1"), rejectedBrightSampleWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
