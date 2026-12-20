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
func TestMirrorBuildAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runMirrorBuild(nil, strings.NewReader("{\"Files\":{\"a.go\":\"//go:build art && !draft\\n\\npackage p\"},\"At\":\"a.go\",\"Key\":\"art\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "included" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestMirrorBuildBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"{\"Files\":{\"a.go\":\"//go:build art && !draft\\n\\npackage p\"},\"At\":\"a.go\",\"Key\":\"art\"}", "{\"Files\":{\"a.go\":\"//go:build art && !draft\\n\\npackage p\"},\"At\":\"a.go\",\"Key\":\"art\"}"})
	var output bytes.Buffer
	if err := runMirrorBuild([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "included" || got[1] != "included" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestMirrorBuildRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runMirrorBuild([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"a.go\":\"//go:build art && !draft\\n\\npackage p\"},\"At\":\"a.go\",\"Key\":\"art\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedMirrorBuildWriter struct{}

func (rejectedMirrorBuildWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMirrorBuildPropagatesOutputFailure(t *testing.T) {
	if err := runMirrorBuild(nil, strings.NewReader("{\"Files\":{\"a.go\":\"//go:build art && !draft\\n\\npackage p\"},\"At\":\"a.go\",\"Key\":\"art\"}"), rejectedMirrorBuildWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
