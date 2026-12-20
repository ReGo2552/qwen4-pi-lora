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
func TestCommentMarksAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runCommentMarks(nil, strings.NewReader("package p\n// TODO x\n// TODO y\nvar S=\"TODO\""), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestCommentMarksBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"package p\n// TODO x\n// TODO y\nvar S=\"TODO\"", "package p\n// TODO x\n// TODO y\nvar S=\"TODO\""})
	var output bytes.Buffer
	if err := runCommentMarks([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "2" || got[1] != "2" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestCommentMarksRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runCommentMarks([]string{"--missing-argument-mode"}, strings.NewReader("package p\n// TODO x\n// TODO y\nvar S=\"TODO\""), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedCommentMarksWriter struct{}

func (rejectedCommentMarksWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestCommentMarksPropagatesOutputFailure(t *testing.T) {
	if err := runCommentMarks(nil, strings.NewReader("package p\n// TODO x\n// TODO y\nvar S=\"TODO\""), rejectedCommentMarksWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
