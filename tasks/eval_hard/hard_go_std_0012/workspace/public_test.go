package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func compareJSON(t *testing.T, got []byte, want string) {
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

type sample struct {
	name    string
	request string
	want    string
}

func checkSamples(t *testing.T, examples []sample) {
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
			compareJSON(t, out.Bytes(), ex.want)
		})
	}
}

var publishedExamples = []sample{
	{`tag`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["tag:red"]}`, `[["a","b"]]`},
	{`ordered universe`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["*"]}`, `[["z","a","b","d"]]`},
	{`bad adjacent`, `{"Docs":[{"ID":"z","Tags":["blue","draft"]},{"ID":"a","Tags":["red"]},{"ID":"b","Tags":["blue","red"]},{"ID":"d","Tags":[]}],"Named":{},"Queries":["id:a id:b"]}`, ``},
}

func TestBatchContract(t *testing.T) {
	first := publishedExamples[0]
	if first.want == "" {
		t.Fatal("first example must be valid")
	}
	var out bytes.Buffer
	input := first.request + "\n" + first.request
	if err := Execute(bytes.NewBufferString(input), &out, Options{Format: "stream"}); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&out)
	for n := 0; n < 2; n++ {
		var row json.RawMessage
		if err := dec.Decode(&row); err != nil {
			t.Fatal(err)
		}
		compareJSON(t, row, first.want)
	}
	if err := requireEnd(dec); err != nil {
		t.Fatal(err)
	}
}

func TestMalformedEnvelopeEmitsNothing(t *testing.T) {
	var out bytes.Buffer
	data := publishedExamples[0].request + "\n" + "{"
	err := Execute(bytes.NewBufferString(data), &out, Options{Format: "stream"})
	if err == nil || out.Len() != 0 {
		t.Fatalf("err=%v, output=%q", err, out.String())
	}
}

func TestPublishedExamples(t *testing.T) { checkSamples(t, publishedExamples) }
