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
func TestLoopMillisAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runLoopMillis(nil, strings.NewReader("R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAgAAACwAAAAAAgABAAAIBQABAAgIACH5BAEEAAEALAAAAAACAAEAgRkGswAAAAAAAAAAAAgFAAEACAgAIfkEAQcAAQAsAAAAAAIAAQCBMgeyAAAAAAAAAAAACAUAAQAICAA7"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "130" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestLoopMillisBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAgAAACwAAAAAAgABAAAIBQABAAgIACH5BAEEAAEALAAAAAACAAEAgRkGswAAAAAAAAAAAAgFAAEACAgAIfkEAQcAAQAsAAAAAAIAAQCBMgeyAAAAAAAAAAAACAUAAQAICAA7", "R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAgAAACwAAAAAAgABAAAIBQABAAgIACH5BAEEAAEALAAAAAACAAEAgRkGswAAAAAAAAAAAAgFAAEACAgAIfkEAQcAAQAsAAAAAAIAAQCBMgeyAAAAAAAAAAAACAUAAQAICAA7"})
	var output bytes.Buffer
	if err := runLoopMillis([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "130" || got[1] != "130" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestLoopMillisRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runLoopMillis([]string{"--missing-argument-mode"}, strings.NewReader("R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAgAAACwAAAAAAgABAAAIBQABAAgIACH5BAEEAAEALAAAAAACAAEAgRkGswAAAAAAAAAAAAgFAAEACAgAIfkEAQcAAQAsAAAAAAIAAQCBMgeyAAAAAAAAAAAACAUAAQAICAA7"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedLoopMillisWriter struct{}

func (rejectedLoopMillisWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLoopMillisPropagatesOutputFailure(t *testing.T) {
	if err := runLoopMillis(nil, strings.NewReader("R0lGODlhAgABAIEAAAAFtAAAAAAAAAAAACH/C05FVFNDQVBFMi4wAwECAAAh+QQAAgAAACwAAAAAAgABAAAIBQABAAgIACH5BAEEAAEALAAAAAACAAEAgRkGswAAAAAAAAAAAAgFAAEACAgAIfkEAQcAAQAsAAAAAAIAAQCBMgeyAAAAAAAAAAAACAUAAQAICAA7"), rejectedLoopMillisWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
