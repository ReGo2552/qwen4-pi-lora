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
	}{{map[string]string{"lines": "zen|2\nink|3\nzen|-2"}, []string{"{\"lane\":\"zen\",\"sum\":0}", "{\"lane\":\"ink\",\"sum\":3}"}}, {map[string]string{"lines": "a\"b|3\nbad|x\nя|-1"}, []string{"{\"lane\":\"a\\\"b\",\"sum\":3}", "{\"lane\":\"я\",\"sum\":-1}"}}, {map[string]string{"lines": "none|x"}, []string{}}} {
		b, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		Routes().ServeHTTP(rr, httptest.NewRequest("POST", "/export/rollup", bytes.NewReader(b)))
		want := ""
		for _, line := range tc.want {
			want += line + "\n"
		}
		if rr.Code != 200 || strings.SplitN(rr.Header().Get("Content-Type"), ";", 2)[0] != "application/x-ndjson" || rr.Body.String() != want {
			t.Errorf("%v: status=%d type=%s body=%q want %q", tc.p, rr.Code, rr.Header().Get("Content-Type"), rr.Body.String(), want)
		}
	}
}
