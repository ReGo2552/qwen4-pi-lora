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

func TestIndependentreadStudioStools(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"4 X 1\n4 Y 3\n5 Z 8", []string{"X:1", "Y:2", "Z:1"}},
		{"0 A 0", []string{}},
	}
	for _, check := range table {
		got := readStudioStools(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/studio-stools"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "0 A 3\n1 B 2\n3 C 1", 0)
	if first.Source != "0 A 3\n1 B 2\n3 C 1" || !slices.Equal(first.Rows, []string{"A:1", "B:2", "C:1"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	same := call("POST", "", first.Source, 1)
	if same.Revision != 1 {
		t.Fatal("identical publication advanced version")
	}
	other := call("POST", "", first.Source+"\n", 1)
	if other.Revision != 2 {
		t.Fatal("distinct source was coalesced")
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
				q := httptest.NewRequest("GET", "/api/studio-stools", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/studio-stools", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
