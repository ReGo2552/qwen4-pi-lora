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
	{`bottom-first`, `{"Data":"0309000002060001","Height":2,"Width":3}`, `[[6,6,0],[9,9,9]]`},
	{`odd-literal`, `{"Data":"0003010203fe02040001","Height":1,"Width":5}`, `[[1,2,3,4,4]]`},
	{`even-literal`, `{"Data":"0004050607080001","Height":1,"Width":4}`, `[[5,6,7,8]]`},
	{`delta-relative`, `{"Data":"01080002020102050001","Height":2,"Width":5}`, `[[0,0,0,5,5],[8,0,0,0,0]]`},
	{`delta-past`, `{"Data":"000202000001","Height":2,"Width":2}`, ``},
	{`last-eol`, `{"Data":"010200000001","Height":1,"Width":1}`, `[[2]]`},
	{`no-padding`, `{"Data":"0003030405","Height":1,"Width":3}`, ``},
	{`trailing`, `{"Data":"0001ff","Height":1,"Width":1}`, ``},
	{`data-after-last-eol`, `{"Data":"000001080001","Height":1,"Width":1}`, ``},
	{`truncated-delta`, `{"Data":"000201","Height":5,"Width":5}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
