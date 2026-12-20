package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestHiddenAPIConcurrencyAndDelete(t *testing.T) {
	srv := httptest.NewServer(NewServer(NewNoteStore()))
	defer srv.Close()

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 5; i++ {
				payload := fmt.Sprintf(`{"title":"note-%d-%d","body":"hello"}`, id, i)
				resp, err := http.Post(srv.URL+"/api/notes", "application/json", bytes.NewBufferString(payload))
				if err != nil {
					t.Errorf("POST failed: %v", err)
					return
				}
				resp.Body.Close()

				getResp, err := http.Get(srv.URL + "/api/notes")
				if err != nil {
					t.Errorf("GET failed: %v", err)
					return
				}
				getResp.Body.Close()
			}
		}(g)
	}
	wg.Wait()

	// Verify list has 40 notes and DELETE works + returns 404 on second delete.
	resp, err := http.Get(srv.URL + "/api/notes")
	if err != nil {
		t.Fatalf("GET /api/notes: %v", err)
	}
	defer resp.Body.Close()
	var notes []Note
	if err := json.NewDecoder(resp.Body).Decode(&notes); err != nil {
		t.Fatalf("decode notes: %v", err)
	}
	if len(notes) != 40 {
		t.Fatalf("expected 40 notes, got %d", len(notes))
	}

	delReq, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/notes/%d", srv.URL, notes[0].ID), nil)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("DELETE: %v", err)
	}
	delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 No Content, got %d", delResp.StatusCode)
	}

	delReq2, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/api/notes/%d", srv.URL, notes[0].ID), nil)
	delResp2, err := http.DefaultClient.Do(delReq2)
	if err != nil {
		t.Fatalf("second DELETE: %v", err)
	}
	delResp2.Body.Close()
	if delResp2.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 on already deleted note, got %d", delResp2.StatusCode)
	}
}
