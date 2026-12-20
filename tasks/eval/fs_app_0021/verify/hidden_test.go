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
	}{{map[string]string{"action": "append", "cue": "open", "before": ""}, []string{"open"}}, {map[string]string{"action": "append", "cue": "walk", "before": ""}, []string{"open", "walk"}}, {map[string]string{"action": "append", "cue": "bow", "before": ""}, []string{"open", "walk", "bow"}}, {map[string]string{"action": "move", "cue": "open", "before": "bow"}, []string{"walk", "open", "bow"}}, {map[string]string{"action": "move", "cue": "bow", "before": "walk"}, []string{"bow", "walk", "open"}}, {map[string]string{"action": "drop", "cue": "walk", "before": ""}, []string{"bow", "open"}}, {map[string]string{"action": "move", "cue": "bow", "before": "unknown"}, []string{"bow", "open"}}} {
		raw, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/cues", bytes.NewReader(raw)))
		var body map[string][]string
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, e)
		}
		if got := body["queue"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("submit %v: got %q want %q", tc.p, got, tc.want)
		}
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/cues", nil))
		body = nil
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || !reflect.DeepEqual(body["queue"], tc.want) {
			t.Errorf("snapshot %v: %s", tc.p, rr.Body)
		}
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/cues", strings.NewReader("{")))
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
				h.ServeHTTP(r, httptest.NewRequest("GET", "/api/cues", nil))
				if r.Code != 200 {
					t.Errorf("read status %v", r.Code)
				}
			}
		}()
	}
	wg.Wait()
}
