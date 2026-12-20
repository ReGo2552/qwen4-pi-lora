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
func TestWeekLabelsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runWeekLabels(nil, strings.NewReader("2021-01-01\n2021-01-04"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2020-W53\n2021-W01" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestWeekLabelsBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runWeekLabels([]string{"--args", "2021-01-01\n2021-01-04", "2021-01-01\n2021-01-04"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "2020-W53\n2021-W01"+"\n"+"2020-W53\n2021-W01" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestWeekLabelsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runWeekLabels([]string{"--missing-argument-mode"}, strings.NewReader("2021-01-01\n2021-01-04"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedWeekLabelsWriter struct{}

func (rejectedWeekLabelsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestWeekLabelsPropagatesOutputFailure(t *testing.T) {
	if err := runWeekLabels(nil, strings.NewReader("2021-01-01\n2021-01-04"), rejectedWeekLabelsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
