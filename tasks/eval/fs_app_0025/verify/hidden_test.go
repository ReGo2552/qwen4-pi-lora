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
	}{{map[string]string{"action": "start", "tick": "10"}, []string{"running", "elapsed=0"}}, {map[string]string{"action": "read", "tick": "14"}, []string{"running", "elapsed=4"}}, {map[string]string{"action": "pause", "tick": "16"}, []string{"paused", "elapsed=6"}}, {map[string]string{"action": "start", "tick": "20"}, []string{"running", "elapsed=6"}}, {map[string]string{"action": "pause", "tick": "22"}, []string{"paused", "elapsed=8"}}, {map[string]string{"action": "read", "tick": "3"}, []string{"paused", "elapsed=8"}}} {
		raw, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/watch", bytes.NewReader(raw)))
		var body map[string][]string
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, e)
		}
		if got := body["display"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("submit %v: got %q want %q", tc.p, got, tc.want)
		}
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/watch", nil))
		body = nil
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || !reflect.DeepEqual(body["display"], tc.want) {
			t.Errorf("snapshot %v: %s", tc.p, rr.Body)
		}
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/watch", strings.NewReader("{")))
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
				h.ServeHTTP(r, httptest.NewRequest("GET", "/api/watch", nil))
				if r.Code != 200 {
					t.Errorf("read status %v", r.Code)
				}
			}
		}()
	}
	wg.Wait()
}
