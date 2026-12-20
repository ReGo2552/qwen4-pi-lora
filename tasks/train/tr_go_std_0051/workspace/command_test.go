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
func TestChangedTilesAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runChangedTiles(nil, strings.NewReader("{\"Files\":{\"a/p\":\"red\",\"b/p\":\"ink\",\"a/q\":\"ok\",\"b/q\":\"ok\"},\"At\":\"a\",\"Key\":\"b\"}"), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "p" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestChangedTilesBatchOption(t *testing.T) {
	var output bytes.Buffer
	if err := runChangedTiles([]string{"--args", "{\"Files\":{\"a/p\":\"red\",\"b/p\":\"ink\",\"a/q\":\"ok\",\"b/q\":\"ok\"},\"At\":\"a\",\"Key\":\"b\"}", "{\"Files\":{\"a/p\":\"red\",\"b/p\":\"ink\",\"a/q\":\"ok\",\"b/q\":\"ok\"},\"At\":\"a\",\"Key\":\"b\"}"}, strings.NewReader("ignored"), &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "p"+"\n"+"p" {
		t.Fatalf("two arguments: %q", got)
	}
}
func TestChangedTilesRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runChangedTiles([]string{"--missing-argument-mode"}, strings.NewReader("{\"Files\":{\"a/p\":\"red\",\"b/p\":\"ink\",\"a/q\":\"ok\",\"b/q\":\"ok\"},\"At\":\"a\",\"Key\":\"b\"}"), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedChangedTilesWriter struct{}

func (rejectedChangedTilesWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestChangedTilesPropagatesOutputFailure(t *testing.T) {
	if err := runChangedTiles(nil, strings.NewReader("{\"Files\":{\"a/p\":\"red\",\"b/p\":\"ink\",\"a/q\":\"ok\",\"b/q\":\"ok\"},\"At\":\"a\",\"Key\":\"b\"}"), rejectedChangedTilesWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
