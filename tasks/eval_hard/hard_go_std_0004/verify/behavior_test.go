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
	{`running note`, `{"PPQ":100,"Tracks":["00913c40023d30013e0000ff2f00"]}`, `["0:0:1:60","10000:0:1:61"]`},
	{`tempo remainder`, `{"PPQ":3,"Tracks":["01903011019031110190321100ff2f00"]}`, `["166666:0:0:48","333333:0:0:49","500000:0:0:50"]`},
	{`multitrack tempo`, `{"PPQ":100,"Tracks":["01ff510303d09000ff2f00","00923c4002923d3000ff2f00"]}`, `["0:1:2:60","7500:1:2:61"]`},
	{`orphan after text`, `{"PPQ":24,"Tracks":["00903a2300ff010161003b2300ff2f00"]}`, ``},
	{`skip sysex and programs`, `{"PPQ":128,"Tracks":["00c20a00f003001122810092282000ff2f00"]}`, `["500000:0:2:40"]`},
	{`tempo tie`, `{"PPQ":100,"Tracks":["00ff51030186a00090102000ff2f00","00ff5103030d400190112000ff2f00"]}`, `["0:0:0:16","2000:1:0:17"]`},
	{`long delta`, `{"PPQ":24,"Tracks":["8180808000ff2f00"]}`, ``},
	{`absent end`, `{"PPQ":20,"Tracks":["00903c10"]}`, ``},
	{`data byte`, `{"PPQ":20,"Tracks":["00903cff00ff2f00"]}`, ``},
	{`zero tempo`, `{"PPQ":20,"Tracks":["00ff510300000000ff2f00"]}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
