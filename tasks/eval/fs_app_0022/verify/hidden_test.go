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
	}{{map[string]string{"action": "earn", "count": "12"}, []string{"stamps=2", "rewards=2"}}, {map[string]string{"action": "redeem", "count": "3"}, []string{"stamps=2", "rewards=2"}}, {map[string]string{"action": "redeem", "count": "1"}, []string{"stamps=2", "rewards=1"}}, {map[string]string{"action": "earn", "count": "3"}, []string{"stamps=0", "rewards=2"}}, {map[string]string{"action": "earn", "count": "-8"}, []string{"stamps=0", "rewards=2"}}} {
		raw, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/wallet", bytes.NewReader(raw)))
		var body map[string][]string
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || rr.Code != 200 {
			t.Fatalf("status=%d body=%s err=%v", rr.Code, rr.Body, e)
		}
		if got := body["wallet"]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("submit %v: got %q want %q", tc.p, got, tc.want)
		}
		rr = httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest("GET", "/api/wallet", nil))
		body = nil
		if e := json.Unmarshal(rr.Body.Bytes(), &body); e != nil || !reflect.DeepEqual(body["wallet"], tc.want) {
			t.Errorf("snapshot %v: %s", tc.p, rr.Body)
		}
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest("POST", "/api/wallet", strings.NewReader("{")))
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
				h.ServeHTTP(r, httptest.NewRequest("GET", "/api/wallet", nil))
				if r.Code != 200 {
					t.Errorf("read status %v", r.Code)
				}
			}
		}()
	}
	wg.Wait()
}
