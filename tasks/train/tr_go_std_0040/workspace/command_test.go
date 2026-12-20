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
func TestExportedMethodsAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runExportedMethods(nil, strings.NewReader("package p; type T int;func Top(){};func(T) Play(){}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Play" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestExportedMethodsBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "package p; type T int;func Top(){};func(T) Play(){}"})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runExportedMethods([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "Play" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestExportedMethodsRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runExportedMethods([]string{"--missing-argument-mode"}, strings.NewReader("package p; type T int;func Top(){};func(T) Play(){}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedExportedMethodsWriter struct{}

func (rejectedExportedMethodsWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestExportedMethodsPropagatesOutputFailure(t *testing.T) {
	if err := runExportedMethods(nil, strings.NewReader("package p; type T int;func Top(){};func(T) Play(){}"), rejectedExportedMethodsWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
