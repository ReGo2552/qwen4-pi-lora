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
func TestMessageEntriesAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runMessageEntries(nil, strings.NewReader("msgstr \"\"\nmsgstr \"A\"\n\"B\""), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "[\"\",\"AB\"]" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestMessageEntriesBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"msgstr \"\"\nmsgstr \"A\"\n\"B\"", "msgstr \"\"\nmsgstr \"A\"\n\"B\""})
	var output bytes.Buffer
	if err := runMessageEntries([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "[\"\",\"AB\"]" || got[1] != "[\"\",\"AB\"]" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestMessageEntriesRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runMessageEntries([]string{"--missing-argument-mode"}, strings.NewReader("msgstr \"\"\nmsgstr \"A\"\n\"B\""), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedMessageEntriesWriter struct{}

func (rejectedMessageEntriesWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMessageEntriesPropagatesOutputFailure(t *testing.T) {
	if err := runMessageEntries(nil, strings.NewReader("msgstr \"\"\nmsgstr \"A\"\n\"B\""), rejectedMessageEntriesWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
