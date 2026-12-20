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
func TestContentsPageAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runContentsPage(nil, strings.NewReader("{\"Files\":{\"vol/all\":\"b\\na\",\"vol/b\":\"Bee\",\"vol/a\":\"A\"},\"At\":\"vol/all\",\"Key\":\"\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Bee\nA" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestContentsPageBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runContentsPage([]string{"--args", "{\"Files\":{\"vol/all\":\"b\\na\",\"vol/b\":\"Bee\",\"vol/a\":\"A\"},\"At\":\"vol/all\",\"Key\":\"\"}", "{\"Files\":{\"vol/all\":\"b\\na\",\"vol/b\":\"Bee\",\"vol/a\":\"A\"},\"At\":\"vol/all\",\"Key\":\"\"}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "Bee\nA"+"\n"+"Bee\nA" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestContentsPageRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runContentsPage([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"vol/all\":\"b\\na\",\"vol/b\":\"Bee\",\"vol/a\":\"A\"},\"At\":\"vol/all\",\"Key\":\"\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedContentsPageWriter struct{}

func (rejectedContentsPageWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestContentsPagePropagatesOutputFailure(t *testing.T) {
	if err := runContentsPage(nil, strings.NewReader("{\"Files\":{\"vol/all\":\"b\\na\",\"vol/b\":\"Bee\",\"vol/a\":\"A\"},\"At\":\"vol/all\",\"Key\":\"\"}"), rejectedContentsPageWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
