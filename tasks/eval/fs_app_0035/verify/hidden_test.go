package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExport(t *testing.T) {
	for _, tc := range []struct {
		p    map[string]string
		want []string
	}{{map[string]string{"lines": "1 2 3\n4 5 6", "orientation": "cw"}, []string{"P2", "2 3", "15", "4 1", "5 2", "6 3"}}, {map[string]string{"lines": "3 0\n2 15", "orientation": "normal"}, []string{"P2", "2 2", "15", "3 0", "2 15"}}, {map[string]string{"lines": "1 2\n4", "orientation": "normal"}, []string{}}, {map[string]string{"lines": "16", "orientation": "cw"}, []string{}}, {map[string]string{"lines": "1", "orientation": "ccw"}, []string{}}} {
		b, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		Routes().ServeHTTP(rr, httptest.NewRequest("POST", "/export/proof", bytes.NewReader(b)))
		want := ""
		for _, line := range tc.want {
			want += line + "\n"
		}
		if rr.Code != 200 || strings.SplitN(rr.Header().Get("Content-Type"), ";", 2)[0] != "image/x-portable-graymap" || rr.Body.String() != want {
			t.Errorf("%v: status=%d type=%s body=%q want %q", tc.p, rr.Code, rr.Header().Get("Content-Type"), rr.Body.String(), want)
		}
	}
}
