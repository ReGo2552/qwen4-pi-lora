package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestIndependentreadChoirBreaths(t *testing.T) {
	table := []struct {
		source string
		want   []string
	}{
		{"4\n5", []string{"0"}},
		{"2", []string{"1"}},
	}
	for _, check := range table {
		got := readChoirBreaths(check.source)
		if !slices.Equal(got, check.want) {
			t.Errorf("source %q, got %q; want %q", check.source, got, check.want)
		}
	}
}

func TestPublicationTransport(t *testing.T) {
	handler := desk()
	call := func(verb, query, text string, base int) snapshot {
		payload, _ := json.Marshal(map[string]any{"text": text, "base": base})
		req := httptest.NewRequest(verb, "/api/choir-breaths"+query, bytes.NewReader(payload))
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
	first := call("POST", "", "3\n1 2 1", 0)
	if first.Source != "3\n1 2 1" || !slices.Equal(first.Rows, []string{"3"}) || first.Revision != 1 {
		t.Fatalf("first publication: %#v", first)
	}
	call("POST", "", "4\n5", 1)
	srv := httptest.NewServer(handler)
	defer srv.Close()
	client := http.Client{Timeout: 2 * time.Second}
	response, err := client.Get(srv.URL + "/api/choir-breaths/watch?after=0")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.Header.Get("Content-Type") != "text/event-stream" || !strings.Contains(string(data), "id: 2\nevent: choir-breaths\n") || !strings.HasSuffix(string(data), "\n\n") {
		t.Fatalf("wrong event: %q", data)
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
				q := httptest.NewRequest("GET", "/api/choir-breaths", nil)
				if (j+i)%2 == 1 {
					q = httptest.NewRequest("POST", "/api/choir-breaths", strings.NewReader(fmt.Sprintf("{\"base\":0,\"text\":\"%d\"}", i)))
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
