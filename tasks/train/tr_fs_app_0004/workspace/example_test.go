package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestPressSequence(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/print-preview?edition=A", nil)
	w := httptest.NewRecorder()
	makeService().ServeHTTP(w, r)
	var proof struct{ Pages []struct{ Ref string } }
	json.Unmarshal(w.Body.Bytes(), &proof)
	if len(proof.Pages) != 3 || proof.Pages[0].Ref != "G3" {
		t.Fatalf("missing production sequence A: HTTP %d %s", w.Code, w.Body.String())
	}
}
