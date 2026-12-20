package main

import (
	"bytes"
	"encoding/json"
	"reflect"

	"testing"
)

func gradeCompareJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var actual, expected any
	dg := json.NewDecoder(bytes.NewReader(got))
	dg.UseNumber()
	if err := dg.Decode(&actual); err != nil {
		t.Fatalf("report is not JSON: %v: %s", err, got)
	}
	dw := json.NewDecoder(bytes.NewBufferString(want))
	dw.UseNumber()
	if err := dw.Decode(&expected); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("report = %s; want %s", got, want)
	}
}

type gradeCase struct {
	name    string
	request string
	want    string
}

func gradeSamples(t *testing.T, examples []gradeCase) {
	t.Helper()
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Execute(bytes.NewBufferString(ex.request), &out, Options{Format: "single"})
			if ex.want == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("invalid input: err=%v partial=%q", err, out.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("valid input rejected: %v", err)
			}
			gradeCompareJSON(t, out.Bytes(), ex.want)
		})
	}
}

var acceptanceCases = []gradeCase{
	{`scoped includes`, `{"Args":["@a/root"],"Files":{"a/parts/one":"--tag v x","a/root":"@parts/one @parts/one"}}`, `{"Items":["x","x"],"Label":"","Tags":["v","v"]}`},
	{`global terminator`, `{"Args":["@top","@outside"],"Files":{"top":"--label ok -- @unread @@literal"}}`, `{"Items":["@unread","@@literal","@outside"],"Label":"ok","Tags":[]}`},
	{`lexical states`, `{"Args":["@a"],"Files":{"a":"x#tag # ignore\n'' 'a'\"b\" c\\ d '#q'"}}`, `{"Items":["x#tag","","ab","c d","#q"],"Label":"","Tags":[]}`},
	{`logical continuation`, `{"Args":["@x"],"Files":{"x":"--tag=ab\\\ncd a\\#b"}}`, `{"Items":["a#b"],"Label":"","Tags":["abcd"]}`},
	{`cross source option`, `{"Args":["@flags","two"],"Files":{"flags":"--label"}}`, `{"Items":[],"Label":"two","Tags":[]}`},
	{`escape include`, `{"Args":["@@form","@@@x"],"Files":{}}`, `{"Items":["@form","@@x"],"Label":"","Tags":[]}`},
	{`cycle`, `{"Args":["@x"],"Files":{"d/y":"@../x","x":"@d/y"}}`, ``},
	{`reset tags`, `{"Args":["--tag=a","--clear-tags","--tag=","--label=","--"],"Files":{}}`, `{"Items":[],"Label":"","Tags":[""]}`},
	{`unknown`, `{"Args":["--paper"],"Files":{}}`, ``},
	{`dangling quote`, `{"Args":["@a"],"Files":{"a":"abc 'x"}}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
