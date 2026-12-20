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
	}{{map[string]string{"second": "65"}, []string{"Listening room", "+0s"}}, {map[string]string{"second": "149"}, []string{"Credits", "+29s"}}, {map[string]string{"second": "0"}, []string{"Intro", "+0s"}}, {map[string]string{"second": "150"}, []string{}}} {
		q := url.Values{}
		for k, v := range tc.params {
			q.Set(k, v)
		}
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/now"+"?"+q.Encode(), nil))
		var body map[string][]string
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, err)
		}
		if got := body["chapter"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v: got %q want %q", tc.params, got, tc.want)
		}
	}
}
