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

func TestIndependentreadCanvasPanels(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"4\np q r s", []string{"p s q r"}},
		{"1\nA A", []string{"A", "A"}},
	}
	for _, check := range table {
		got := readCanvasPanels(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/canvas-panels"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "5\nA B C D E x y z", 0)
	if first.Source != "5\nA B C D E x y z" || !slices.Equal(first.Rows, []string{"A E B D C", "x y z"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	other := call("POST", "?lane=ash", "4\np q r s", 0)
	if other.Revision != 1 || other.Source != "4\np q r s" {
		t.Fatal("ash writer selected wrong lane")
	}
	if got := call("GET", "?lane=oak", "", 0); got.Source != first.Source || got.Revision != 1 {
		t.Fatal("oak overwritten")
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
				q := httptest.NewRequest("GET", "/api/canvas-panels", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/canvas-panels", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
