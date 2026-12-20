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
	{`ordered-boundary`, `{"Batches":[[{"From":{"Column":1,"Line":0},"Text":"x","To":{"Column":3,"Line":0}},{"From":{"Column":1,"Line":0},"Text":"1","To":{"Column":1,"Line":0}},{"From":{"Column":1,"Line":0},"Text":"2","To":{"Column":1,"Line":0}},{"From":{"Column":3,"Line":0},"Text":"3","To":{"Column":3,"Line":0}}]],"Text":"aBCd"}`, `"a12x3d"`},
	{`pair`, `{"Batches":[[{"From":{"Column":1,"Line":0},"Text":"!","To":{"Column":3,"Line":0}}]],"Text":"а😀c"}`, `"а!c"`},
	{`half`, `{"Batches":[[{"From":{"Column":2,"Line":0},"Text":"x","To":{"Column":2,"Line":0}}]],"Text":"а😀c"}`, ``},
	{`crlf-cut`, `{"Batches":[[{"From":{"Column":1,"Line":0},"Text":"/","To":{"Column":0,"Line":1}},{"From":{"Column":0,"Line":2},"Text":"X","To":{"Column":0,"Line":2}}]],"Text":"A\r\nB\n"}`, `"A/B\nX"`},
	{`new-positions`, `{"Batches":[[{"From":{"Column":1,"Line":0},"Text":"—","To":{"Column":0,"Line":1}}],[{"From":{"Column":1,"Line":0},"Text":"?","To":{"Column":2,"Line":0}}]],"Text":"a\nb"}`, `"a?b"`},
	{`inside`, `{"Batches":[[{"From":{"Column":1,"Line":0},"Text":"x","To":{"Column":4,"Line":0}},{"From":{"Column":3,"Line":0},"Text":"y","To":{"Column":3,"Line":0}}]],"Text":"abcdef"}`, ``},
	{`bare-cr`, `{"Batches":[[{"From":{"Column":1,"Line":0},"Text":"X","To":{"Column":2,"Line":0}}]],"Text":"a\rb"}`, `"aXb"`},
	{`empty-trailing`, `{"Batches":[[{"From":{"Column":0,"Line":1},"Text":"q","To":{"Column":0,"Line":1}}]],"Text":"\r\n"}`, `"\r\nq"`},
	{`reverse`, `{"Batches":[[{"From":{"Column":0,"Line":1},"Text":"","To":{"Column":1,"Line":0}}]],"Text":"a\nb"}`, ``},
	{`second-batch-invalid`, `{"Batches":[[{"From":{"Column":0,"Line":0},"Text":"","To":{"Column":1,"Line":0}}],[{"From":{"Column":1,"Line":0},"Text":"x","To":{"Column":1,"Line":0}}]],"Text":"x"}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
