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
func TestTestOutcomesAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runTestOutcomes(nil, strings.NewReader("{\"Action\":\"pass\",\"Test\":\"TestA\"}\n{\"Action\":\"pass\",\"Test\":\"TestA/edge\"}\n{\"Action\":\"pass\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "pass=1 fail=0 skip=0" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestTestOutcomesBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runTestOutcomes([]string{"--args", "{\"Action\":\"pass\",\"Test\":\"TestA\"}\n{\"Action\":\"pass\",\"Test\":\"TestA/edge\"}\n{\"Action\":\"pass\"}", "{\"Action\":\"pass\",\"Test\":\"TestA\"}\n{\"Action\":\"pass\",\"Test\":\"TestA/edge\"}\n{\"Action\":\"pass\"}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "pass=1 fail=0 skip=0"+"\n"+"pass=1 fail=0 skip=0" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestTestOutcomesRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runTestOutcomes([]string{"--missing-argument-mode"}, strings.NewReader("{\"Action\":\"pass\",\"Test\":\"TestA\"}\n{\"Action\":\"pass\",\"Test\":\"TestA/edge\"}\n{\"Action\":\"pass\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedTestOutcomesWriter struct{}

func (rejectedTestOutcomesWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestTestOutcomesPropagatesOutputFailure(t *testing.T) {
	if err := runTestOutcomes(nil, strings.NewReader("{\"Action\":\"pass\",\"Test\":\"TestA\"}\n{\"Action\":\"pass\",\"Test\":\"TestA/edge\"}\n{\"Action\":\"pass\"}"), rejectedTestOutcomesWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
