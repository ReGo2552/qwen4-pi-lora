package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestHTTPResults(t *testing.T) {
	h := Routes()
	for _, tc := range []struct {
		params map[string]string
		want   []string
	}{{map[string]string{"portions": "1"}, []string{"flour: 63 g", "yeast: 2 g", "eggs: 1 pcs"}}, {map[string]string{"portions": "8"}, []string{"flour: 500 g", "yeast: 14 g", "eggs: 4 pcs"}}, {map[string]string{"portions": "0"}, []string{}}, {map[string]string{"portions": "2.5"}, []string{}}} {
		q := url.Values{}
		for k, v := range tc.params {
			q.Set(k, v)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/batch"+"?"+q.Encode(), nil))
		var body map[string][]string
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, err)
		}
		if got := body["shopping"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v: got %q want %q", tc.params, got, tc.want)
		}
	}
}
