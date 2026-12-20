package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestSubmit(t *testing.T) {
	h := Routes()
	for _, tc := range []struct {
		p    map[string]string
		want []string
	}{{map[string]string{"names": "Ada, Bea, Cy", "offset": "-1"}, []string{"Cy", "Ada", "Bea"}}, {map[string]string{"names": "A,B,A", "offset": "7"}, []string{"B", "A", "A"}}, {map[string]string{"names": "", "offset": "5"}, []string{}}, {map[string]string{"names": "A", "offset": "x"}, []string{}}} {
		raw, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/rotation", bytes.NewReader(raw)))
		var body map[string][]string
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, e)
		}
		if got := body["order"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("submit %v: got %q want %q", tc.p, got, tc.want)
		}

	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/rotation", strings.NewReader("{")))
	if rr.Code != 400 {
		t.Errorf("malformed JSON status: %d", rr.Code)
	}
}
