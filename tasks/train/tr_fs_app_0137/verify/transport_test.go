package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestIndependentreadMotionSlates(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"7 7 7", []string{"0:7,7,7", "next:7"}},
		{"5 2 -1", []string{"0:5,2,-1", "1:-3,-3", "next:-4"}},
	}
	for _, check := range table {
		got := readMotionSlates(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/motion-slates"+query, bytes.NewReader(payload))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("HTTP %s %s: %d", verb, query, rec.Code)
		}
		var display snapshot
		if e := json.Unmarshal(rec.Body.Bytes(), &display); e != nil {
			t.Fatal(e)
		}
		return display
	}
	first := call("POST", "", "3 6 11 18", 0)
	if first.Source != "3 6 11 18" || !slices.Equal(first.Rows, []string{"0:3,6,11,18", "1:3,5,7", "2:2,2", "next:27"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	second := call("POST", "", "7 7 7", 1)
	if second.Source != "3 6 11 18\n7 7 7" {
		t.Fatal("append lost a record separator")
	}
}
func TestReadersAndPublishersOverlap(t *testing.T) {
	mux := desk()
	var group sync.WaitGroup
	for i := 0; i < 8; i++ {
		group.Add(1)
		go func(i int) {
			defer group.Done()
			for j := 0; j < 4; j++ {
				q := httptest.NewRequest("GET", "/api/motion-slates", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/motion-slates", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
				}
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, q)
				if rec.Code != http.StatusOK {
					t.Errorf("concurrent read/write HTTP %d", rec.Code)
					return
				}
			}
		}(i)
	}
	group.Wait()
}
