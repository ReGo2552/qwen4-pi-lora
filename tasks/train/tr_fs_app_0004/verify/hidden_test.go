package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIndependentPrintEditions(t *testing.T) {
	h := makeService()
	for _, tc := range []struct{ id, want string }{{"B", "M4=matte;G2=gloss"}, {"A", "G3=gloss;M1=matte;G1=gloss"}, {"B", "M4=matte;G2=gloss"}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/print-preview?edition="+tc.id, nil))
		var res struct{ Pages []struct{ Ref, Kind string } }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil {
			t.Fatalf("edition %s: %d %s", tc.id, w.Code, w.Body.String())
		}
		var rows []string
		for _, p := range res.Pages {
			rows = append(rows, p.Ref+"="+p.Kind)
		}
		if strings.Join(rows, ";") != tc.want {
			t.Fatal(rows)
		}
	}
}
