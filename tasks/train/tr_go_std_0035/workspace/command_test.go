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
func TestDraftDownloadAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runDraftDownload(nil, strings.NewReader("{\"Path\":\"/draft?name=rough+copy.txt\",\"Inspect\":[\"Content-Disposition\"]}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "200|attachment; filename=\"rough copy.txt\"|draft" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestDraftDownloadBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runDraftDownload([]string{"--args", "{\"Path\":\"/draft?name=rough+copy.txt\",\"Inspect\":[\"Content-Disposition\"]}", "{\"Path\":\"/draft?name=rough+copy.txt\",\"Inspect\":[\"Content-Disposition\"]}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "200|attachment; filename=\"rough copy.txt\"|draft"+"\n"+"200|attachment; filename=\"rough copy.txt\"|draft" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestDraftDownloadRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runDraftDownload([]string{"--missing-argument-mode"}, strings.NewReader("{\"Path\":\"/draft?name=rough+copy.txt\",\"Inspect\":[\"Content-Disposition\"]}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedDraftDownloadWriter struct{}

func (rejectedDraftDownloadWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestDraftDownloadPropagatesOutputFailure(t *testing.T) {
	if err := runDraftDownload(nil, strings.NewReader("{\"Path\":\"/draft?name=rough+copy.txt\",\"Inspect\":[\"Content-Disposition\"]}"), rejectedDraftDownloadWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
