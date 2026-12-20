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
	}{{map[string]string{"lines": "Tea|Mint\ta\\b"}, []string{"| Dish | Note |", "| --- | --- |", "| Tea\\|Mint | a\\\\b |"}}, {map[string]string{"lines": "Scone\t\nignore\n\tblank"}, []string{"| Dish | Note |", "| --- | --- |", "| Scone |  |"}}, {map[string]string{"lines": ""}, []string{"| Dish | Note |", "| --- | --- |"}}} {
		b, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		Routes().ServeHTTP(rr, httptest.NewRequest("POST", "/export/menu", bytes.NewReader(b)))
		want := ""
		for _, line := range tc.want {
			want += line + "\n"
		}
		if rr.Code != 200 || strings.SplitN(rr.Header().Get("Content-Type"), ";", 2)[0] != "text/markdown" || rr.Body.String() != want {
			t.Errorf("%v: status=%d type=%s body=%q want %q", tc.p, rr.Code, rr.Header().Get("Content-Type"), rr.Body.String(), want)
		}
	}
}
