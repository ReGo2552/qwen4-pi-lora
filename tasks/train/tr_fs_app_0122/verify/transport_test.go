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

func TestIndependentreadTicketColorways(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"выдать A z\nвыдать B a\nснять A\nвыдать C z", []string{"z:1", "a:1"}},
		{"снять X", []string{}},
	}
	for _, check := range table {
		got := readTicketColorways(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/ticket-colorways"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "выдать x red\nвыдать x blue", 0)
	if first.Source != "выдать x red\nвыдать x blue" || !slices.Equal(first.Rows, []string{"blue:1"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	loser := call("POST", "", "выдать A z\nвыдать B a\nснять A\nвыдать C z", 0)
	if loser.Applied || loser.Source != first.Source || loser.Revision != 1 {
		t.Fatal("stale draft changed a publication")
	}
	winner := call("POST", "", "выдать A z\nвыдать B a\nснять A\nвыдать C z", 1)
	if !winner.Applied || winner.Revision != 2 {
		t.Fatal("retry missing")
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
				q := httptest.NewRequest("GET", "/api/ticket-colorways", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/ticket-colorways", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
