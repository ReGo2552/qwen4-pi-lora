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
func TestLabelBatchAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runLabelBatch(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"ink\\\",\\\" \\\",\\\"paper\\\",\\\" ink \\\"]\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "207|1 201\n2 422\n3 201\n4 409" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestLabelBatchBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runLabelBatch([]string{"--args", "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"ink\\\",\\\" \\\",\\\"paper\\\",\\\" ink \\\"]\"}", "{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"ink\\\",\\\" \\\",\\\"paper\\\",\\\" ink \\\"]\"}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "207|1 201\n2 422\n3 201\n4 409"+"\n"+"207|1 201\n2 422\n3 201\n4 409" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestLabelBatchRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runLabelBatch([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"ink\\\",\\\" \\\",\\\"paper\\\",\\\" ink \\\"]\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedLabelBatchWriter struct{}

func (rejectedLabelBatchWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLabelBatchPropagatesOutputFailure(t *testing.T) {
	if err := runLabelBatch(nil, strings.NewReader("{\"Path\":\"/\",\"Method\":\"POST\",\"Body\":\"[\\\"ink\\\",\\\" \\\",\\\"paper\\\",\\\" ink \\\"]\"}"), rejectedLabelBatchWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
