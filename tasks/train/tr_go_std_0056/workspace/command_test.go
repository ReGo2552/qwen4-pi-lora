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
func TestPosterShapeAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runPosterShape(nil, strings.NewReader("iVBORw0KGgoAAAANSUhEUgAAAAMAAAADCAIAAADZSiLoAAAAF0lEQVR4nGNkYGhgYGBgYGBgYoABBAsADfgAhm1rWtMAAAAASUVORK5CYII="), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "3x3 square" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestPosterShapeBatchOption(t *testing.T) {
	d, _ := json.Marshal(map[string]string{"input": "iVBORw0KGgoAAAANSUhEUgAAAAMAAAADCAIAAADZSiLoAAAAF0lEQVR4nGNkYGhgYGBgYGBgYoABBAsADfgAhm1rWtMAAAAASUVORK5CYII="})
	raw := string(d) + "\n" + string(d) + "\n"
	var output bytes.Buffer
	if err := runPosterShape([]string{"--records"}, strings.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&output)
	for i := 0; i < 2; i++ {
		var row map[string]string
		if err := dec.Decode(&row); err != nil || row["output"] != "3x3 square" {
			t.Fatalf("record %d: %v (%v)", i, row, err)
		}
	}
}
func TestPosterShapeRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runPosterShape([]string{"--missing-argument-mode"}, strings.NewReader("iVBORw0KGgoAAAANSUhEUgAAAAMAAAADCAIAAADZSiLoAAAAF0lEQVR4nGNkYGhgYGBgYGBgYoABBAsADfgAhm1rWtMAAAAASUVORK5CYII="), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedPosterShapeWriter struct{}

func (rejectedPosterShapeWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestPosterShapePropagatesOutputFailure(t *testing.T) {
	if err := runPosterShape(nil, strings.NewReader("iVBORw0KGgoAAAANSUhEUgAAAAMAAAADCAIAAADZSiLoAAAAF0lEQVR4nGNkYGhgYGBgYGBgYoABBAsADfgAhm1rWtMAAAAASUVORK5CYII="), rejectedPosterShapeWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
