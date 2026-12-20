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
	}{{map[string]string{"lines": "59:59\n0:02\ninvalid"}, []string{"tracks=2", "1:00:01"}}, {map[string]string{"lines": "1:5\n1:60\n1:+9\n0:00"}, []string{"tracks=1", "0:00:00"}}, {map[string]string{"lines": "125:13"}, []string{"tracks=1", "2:05:13"}}, {map[string]string{"lines": ""}, []string{"tracks=0", "0:00:00"}}} {
		raw, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/duration", bytes.NewReader(raw)))
		var body map[string][]string
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, e)
		}
		if got := body["summary"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("submit %v: got %q want %q", tc.p, got, tc.want)
		}

	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/duration", strings.NewReader("{")))
	if rr.Code != 400 {
		t.Errorf("malformed JSON status: %d", rr.Code)
	}
}
