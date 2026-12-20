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
	}{{map[string]string{"after": "23:50", "limit": "3"}, []string{"23:55", "00:05", "00:40"}}, {map[string]string{"after": "00:40", "limit": "2"}, []string{"00:40", "06:10"}}, {map[string]string{"after": "06:10", "limit": "0"}, []string{}}, {map[string]string{"after": "xx", "limit": "3"}, []string{}}} {
		q := url.Values{}
		for k, v := range tc.params {
			q.Set(k, v)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/departures"+"?"+q.Encode(), nil))
		var body map[string][]string
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, err)
		}
		if got := body["next"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v: got %q want %q", tc.params, got, tc.want)
		}
	}
}
