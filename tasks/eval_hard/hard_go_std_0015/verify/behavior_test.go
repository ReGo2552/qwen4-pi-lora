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
	{`three cycle`, `{"Ballots":[{"Tiers":[["a"],["b"],["c"]],"Weight":1},{"Tiers":[["b"],["c"],["a"]],"Weight":1},{"Tiers":[["c"],["a"],["b"]],"Weight":1}],"Candidates":["c","a","b"]}`, `{"Locked":["a>b:1","b>c:1"],"Order":["a","b","c"]}`},
	{`tied and truncated`, `{"Ballots":[{"Tiers":[["a","b"],["c"]],"Weight":2},{"Tiers":[["d"],["c"]],"Weight":1},{"Tiers":[["c"],["b","d"]],"Weight":3}],"Candidates":["d","c","b","a"]}`, `{"Locked":["c>d:4","b>a:3","c>a:2","c>b:2","d>a:2","b>d:1"],"Order":["c","b","d","a"]}`},
	{`isolated order`, `{"Ballots":[],"Candidates":["d","c","b","a"]}`, `{"Locked":[],"Order":["a","b","c","d"]}`},
	{`dense graph`, `{"Ballots":[{"Tiers":[["a"],["d","b"],["e"]],"Weight":4},{"Tiers":[["b"],["c"],["e","a","d"]],"Weight":2},{"Tiers":[["e"],["a","b"],["d"],["c"]],"Weight":3},{"Tiers":[["d"],["a","c","e"]],"Weight":1}],"Candidates":["e","d","c","b","a"]}`, `{"Locked":["b>c:8","d>c:6","a>d:6","a>c:5","e>c:5","b>d:4","a>b:3","b>e:2","d>e:2","a>e:1"],"Order":["a","b","d","e","c"]}`},
	{`abstention`, `{"Ballots":[{"Tiers":[],"Weight":7},{"Tiers":[["a"],["b","c"]],"Weight":2}],"Candidates":["c","b","a"]}`, `{"Locked":["a>b:2","a>c:2"],"Order":["a","b","c"]}`},
	{`duplicate across tiers`, `{"Ballots":[{"Tiers":[["a","b"],["b"]],"Weight":1}],"Candidates":["a","b"]}`, ``},
	{`empty tier`, `{"Ballots":[{"Tiers":[[],["a","b"]],"Weight":4}],"Candidates":["a","b"]}`, ``},
	{`invalid weight`, `{"Ballots":[{"Tiers":[],"Weight":0}],"Candidates":["a","b"]}`, ``},
	{`duplicate candidate`, `{"Ballots":[],"Candidates":["a","a"]}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
