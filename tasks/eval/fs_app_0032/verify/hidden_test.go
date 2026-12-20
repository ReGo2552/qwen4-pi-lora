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
	}{{map[string]string{"lines": "choir|Lee, Mae\ntwo|Jo \"Jay\""}, []string{"group,name", "choir,\"Lee, Mae\"", "two,\"Jo \"\"Jay\"\"\""}}, {map[string]string{"lines": "é | 日|月\nskip\n |nameless"}, []string{"group,name", "é,日|月"}}, {map[string]string{"lines": ""}, []string{"group,name"}}} {
		b, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		Routes().ServeHTTP(rr, httptest.NewRequest("POST", "/export/contacts", bytes.NewReader(b)))
		want := ""
		for _, line := range tc.want {
			want += line + "\n"
		}
		if rr.Code != 200 || strings.SplitN(rr.Header().Get("Content-Type"), ";", 2)[0] != "text/csv" || rr.Body.String() != want {
			t.Errorf("%v: status=%d type=%s body=%q want %q", tc.p, rr.Code, rr.Header().Get("Content-Type"), rr.Body.String(), want)
		}
	}
}
