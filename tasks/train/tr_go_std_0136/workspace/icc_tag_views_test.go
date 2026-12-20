package icctagviews

import (
	"encoding/hex"
	"sort"
	"strings"
	"testing"
)

func IccTagViews(raw string) (string, error) {

	fields := strings.Split(raw, "|")
	blob, e := hex.DecodeString(fields[0])
	if e != nil {
		return "", e
	}
	tags, e := LoadTags(blob)
	if e != nil {
		return "", e
	}
	if len(fields) > 1 && len(tags[fields[1]]) > 0 {
		tags[fields[1]][0] = 0
	}
	var keys []string
	for k := range tags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		out = append(out, k+":"+hex.EncodeToString(tags[k]))
	}
	return strings.Join(out, ","), nil

}
func TestRegularSharedRangeCopied(t *testing.T) {
	input := "000000027258595a0000001c000000026758595a0000001c000000024142|rXYZ"
	got, err := IccTagViews(input)
	if err != nil {
		t.Fatalf("shared range copied: %v", err)
	}
	const expected = "gXYZ:4142,rXYZ:0042"
	if got != expected {
		t.Errorf("shared range copied: got %q; want %q", got, expected)
	}
}

func TestRegularHeaderOverlap(t *testing.T) {
	input := "00000001746573740000000400000004"
	got, err := IccTagViews(input)
	if err == nil {
		t.Fatalf("invalid header overlap: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularEmpty(t *testing.T) {
	input := "00000000"
	got, err := IccTagViews(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}
