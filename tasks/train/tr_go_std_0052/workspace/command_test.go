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
func TestExecutablePapersAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runExecutablePapers(nil, strings.NewReader("{\"Files\":{\"r\":\"700 run\\n010 skip\",\"run\":\"x\",\"skip\":\"x\"},\"At\":\"r\",\"Key\":\"\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "run" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestExecutablePapersBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "{\"Files\":{\"r\":\"700 run\\n010 skip\",\"run\":\"x\",\"skip\":\"x\"},\"At\":\"r\",\"Key\":\"\"}"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runExecutablePapers([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "run" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestExecutablePapersRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runExecutablePapers([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"r\":\"700 run\\n010 skip\",\"run\":\"x\",\"skip\":\"x\"},\"At\":\"r\",\"Key\":\"\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedExecutablePapersWriter struct{}

func (rejectedExecutablePapersWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestExecutablePapersPropagatesOutputFailure(t *testing.T) {
	if err := runExecutablePapers(nil, strings.NewReader("{\"Files\":{\"r\":\"700 run\\n010 skip\",\"run\":\"x\",\"skip\":\"x\"},\"At\":\"r\",\"Key\":\"\"}"), rejectedExecutablePapersWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
