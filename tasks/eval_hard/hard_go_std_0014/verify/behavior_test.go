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
	{`min blanks before count`, `{"BreakBefore":[],"Pages":["a","b","c","d","e","f","g","h","i","j","k","l","m"],"RightBinding":false,"Sizes":[8,12],"Tumble":false}`, `[{"Back":["b","g"],"Front":["h","a"],"Leaf":0,"Signature":0},{"Back":["d","e"],"Front":["f","c"],"Leaf":1,"Signature":0},{"Back":["j","_"],"Front":["_","i"],"Leaf":0,"Signature":1},{"Back":["l","m"],"Front":["_","k"],"Leaf":1,"Signature":1}]`},
	{`tie larger first`, `{"BreakBefore":[],"Pages":["a","b","c","d","e","f","g","h","i","j","k","l","m","n","o","p","q","r","s","t"],"RightBinding":false,"Sizes":[8,12],"Tumble":false}`, `[{"Back":["b","k"],"Front":["l","a"],"Leaf":0,"Signature":0},{"Back":["d","i"],"Front":["j","c"],"Leaf":1,"Signature":0},{"Back":["f","g"],"Front":["h","e"],"Leaf":2,"Signature":0},{"Back":["n","s"],"Front":["t","m"],"Leaf":0,"Signature":1},{"Back":["p","q"],"Front":["r","o"],"Leaf":1,"Signature":1}]`},
	{`blank tail`, `{"BreakBefore":[],"Pages":["a","b","c","d","e"],"RightBinding":false,"Sizes":[8],"Tumble":false}`, `[{"Back":["b","_"],"Front":["_","a"],"Leaf":0,"Signature":0},{"Back":["d","e"],"Front":["_","c"],"Leaf":1,"Signature":0}]`},
	{`break boundaries`, `{"BreakBefore":["d","k"],"Pages":["a","b","c","d","e","f","g","h","i","j","k","l","m"],"RightBinding":false,"Sizes":[4,8],"Tumble":false}`, `[{"Back":["b","c"],"Front":["_","a"],"Leaf":0,"Signature":0},{"Back":["e","j"],"Front":["_","d"],"Leaf":0,"Signature":1},{"Back":["g","h"],"Front":["i","f"],"Leaf":1,"Signature":1},{"Back":["l","m"],"Front":["_","k"],"Leaf":0,"Signature":2}]`},
	{`right flip`, `{"BreakBefore":[],"Pages":["a","b","c","d","e","f","g"],"RightBinding":true,"Sizes":[8],"Tumble":false}`, `[{"Back":["g","b"],"Front":["a","_"],"Leaf":0,"Signature":0},{"Back":["e","d"],"Front":["c","f"],"Leaf":1,"Signature":0}]`},
	{`double flip`, `{"BreakBefore":[],"Pages":["a","b","c","d","e","f","g","h"],"RightBinding":true,"Sizes":[8],"Tumble":true}`, `[{"Back":["b","g"],"Front":["a","h"],"Leaf":0,"Signature":0},{"Back":["d","e"],"Front":["c","f"],"Leaf":1,"Signature":0}]`},
	{`duplicates in capacities`, `{"BreakBefore":[],"Pages":["a","b","c","d","e","f","g","h","i","j"],"RightBinding":false,"Sizes":[4,8,4,8],"Tumble":false}`, `[{"Back":["b","g"],"Front":["h","a"],"Leaf":0,"Signature":0},{"Back":["d","e"],"Front":["f","c"],"Leaf":1,"Signature":0},{"Back":["j","_"],"Front":["_","i"],"Leaf":0,"Signature":1}]`},
	{`unknown break`, `{"BreakBefore":["b"],"Pages":["a"],"RightBinding":false,"Sizes":[4],"Tumble":false}`, ``},
	{`reused label`, `{"BreakBefore":[],"Pages":["a","a"],"RightBinding":false,"Sizes":[4],"Tumble":false}`, ``},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }
