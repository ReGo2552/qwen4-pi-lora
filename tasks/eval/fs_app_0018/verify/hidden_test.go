package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestSubmit(t *testing.T) {
	h := Routes()
	for _, tc := range []struct {
		p    map[string]string
		want []string
	}{{map[string]string{"action": "reserve", "seats": "A2"}, []string{"A1", "B1", "B2"}}, {map[string]string{"action": "reserve", "seats": "B1,A2"}, []string{"A1", "B1", "B2"}}, {map[string]string{"action": "reserve", "seats": "A1,B2"}, []string{"B1"}}, {map[string]string{"action": "cancel", "seats": "A2"}, []string{"A2", "B1"}}, {map[string]string{"action": "reserve", "seats": "B1,B1"}, []string{"A2", "B1"}}} {
		raw, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/seats", bytes.NewReader(raw)))
		var body map[string][]string
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, e)
		}
		if got := body["free"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("submit %v: got %q want %q", tc.p, got, tc.want)
		}
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/seats", nil))
		body = nil
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || !reflect.DeepEqual(body["free"], tc.want) {
			t.Errorf("snapshot %v: %s", tc.p, rr.Body)
		}
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/seats", strings.NewReader("{")))
	if rr.Code != 400 {
		t.Errorf("malformed JSON status: %d", rr.Code)
	}
}
func TestParallelSnapshots(t *testing.T) {
	h := Routes()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 4; j++ {
				r := httptest.NewRecorder()
				h.ServeHTTP(r, httptest.NewRequest("GET", "/api/seats", nil))
				if r.Code != 200 {
					t.Errorf("read status %v", r.Code)
				}
			}
		}()
	}
	wg.Wait()
}
