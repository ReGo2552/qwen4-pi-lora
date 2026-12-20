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

func TestIndependentreadReedTape(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"5 red\n-2 tan\n0 tan\n5 lime\n8 end", []string{"lime=3", "tan=7"}},
		{"1 a", []string{}},
	}
	for _, check := range table {
		got := readReedTape(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/reed-tape"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "2 red\n6 blue\n9 stop", 0)
	if first.Source != "2 red\n6 blue\n9 stop" || !slices.Equal(first.Rows, []string{"blue=3", "red=4"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	second := call("POST", "", "5 red\n-2 tan\n0 tan\n5 lime\n8 end", 1)
	if second.Source != "2 red\n6 blue\n9 stop\n5 red\n-2 tan\n0 tan\n5 lime\n8 end" {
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
				q := httptest.NewRequest("GET", "/api/reed-tape", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/reed-tape", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
