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
func TestThumbPointerAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runThumbPointer(nil, strings.NewReader("{\"Files\":{\"v/current\":\" swatch \\r\\n\",\"v/ swatch \":\"blue\"},\"At\":\"v/current\",\"Key\":\"\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "blue" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestThumbPointerBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "{\"Files\":{\"v/current\":\" swatch \\r\\n\",\"v/ swatch \":\"blue\"},\"At\":\"v/current\",\"Key\":\"\"}"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runThumbPointer([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "blue" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestThumbPointerRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runThumbPointer([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"v/current\":\" swatch \\r\\n\",\"v/ swatch \":\"blue\"},\"At\":\"v/current\",\"Key\":\"\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedThumbPointerWriter struct{}

func (rejectedThumbPointerWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestThumbPointerPropagatesOutputFailure(t *testing.T) {
	if err := runThumbPointer(nil, strings.NewReader("{\"Files\":{\"v/current\":\" swatch \\r\\n\",\"v/ swatch \":\"blue\"},\"At\":\"v/current\",\"Key\":\"\"}"), rejectedThumbPointerWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
