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
func TestPaintMediaAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runPaintMedia(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"ok\",\"Headers\":{\"Content-Type\":[\"application/vnd.paint+json; label=\\\"red;blue\\\"\"]}}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "202|ok" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestPaintMediaBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"ok\",\"Headers\":{\"Content-Type\":[\"application/vnd.paint+json; label=\\\"red;blue\\\"\"]}}"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runPaintMedia([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "202|ok" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestPaintMediaRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runPaintMedia([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"ok\",\"Headers\":{\"Content-Type\":[\"application/vnd.paint+json; label=\\\"red;blue\\\"\"]}}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedPaintMediaWriter struct{}

func (rejectedPaintMediaWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestPaintMediaPropagatesOutputFailure(t *testing.T) {
	if err := runPaintMedia(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"ok\",\"Headers\":{\"Content-Type\":[\"application/vnd.paint+json; label=\\\"red;blue\\\"\"]}}"), rejectedPaintMediaWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
