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

func TestIndependentreadIndexRings(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"2\n00 10 11 01 00", []string{"0:start", "3:-", "2:-", "1:-", "0:-"}},
		{"3\nxyz 101 101 100", []string{"6:start", "6:=", "7:+"}},
	}
	for _, check := range table {
		got := readIndexRings(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/index-rings"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "3\n000 001 011 010 111 011", 0)
	if first.Source != "3\n000 001 011 010 111 011" || !slices.Equal(first.Rows, []string{"0:start", "1:+", "2:+", "3:+", "5:skip", "2:-"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	second := call("POST", "", "2\n00 10 11 01 00", 1)
	if second.Source != "3\n000 001 011 010 111 011\n2\n00 10 11 01 00" {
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
				q := httptest.NewRequest("GET", "/api/index-rings", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/index-rings", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
