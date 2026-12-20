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

func TestIndependentreadGaugeStrips(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"3 1 1 4", []string{"2:3:dip"}},
		{"2 2", []string{}},
	}
	for _, check := range table {
		got := readGaugeStrips(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/gauge-strips"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "1 2 2 3 1", 0)
	if first.Source != "1 2 2 3 1" || !slices.Equal(first.Rows, []string{"4:4:peak"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	second := call("POST", "", "3 1 1 4", 1)
	if second.Source != "1 2 2 3 1\n3 1 1 4" {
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
				q := httptest.NewRequest("GET", "/api/gauge-strips", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/gauge-strips", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
