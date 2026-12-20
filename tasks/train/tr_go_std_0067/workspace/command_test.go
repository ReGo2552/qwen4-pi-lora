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
func TestConsoleGobAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runConsoleGob(nil, strings.NewReader("KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAO/4ABBWZyb250ARIBAQAJ/4ABBGJhY2sA"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "front:9:on\nback:0:off" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestConsoleGobBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runConsoleGob([]string{"--args", "KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAO/4ABBWZyb250ARIBAQAJ/4ABBGJhY2sA", "KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAO/4ABBWZyb250ARIBAQAJ/4ABBGJhY2sA"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "front:9:on\nback:0:off"+"\n"+"front:9:on\nback:0:off" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestConsoleGobRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runConsoleGob([]string{"--missing-argument-mode"}, strings.NewReader("KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAO/4ABBWZyb250ARIBAQAJ/4ABBGJhY2sA"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedConsoleGobWriter struct{}

func (rejectedConsoleGobWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestConsoleGobPropagatesOutputFailure(t *testing.T) {
	if err := runConsoleGob(nil, strings.NewReader("KH8DAQEERGlhbAH/gAABAwEETmFtZQEMAAEBTgEEAAEDTGl0AQIAAAAO/4ABBWZyb250ARIBAQAJ/4ABBGJhY2sA"), rejectedConsoleGobWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
