package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMovingCard(t *testing.T) {
	w := httptest.NewRecorder()
	makeService().ServeHTTP(w, httptest.NewRequest("PATCH", "/api/cards/c5", strings.NewReader("{\"title\":\"Zinc\"}")))
	var cards []struct{ ID string }
	json.Unmarshal(w.Body.Bytes(), &cards)
	if len(cards) != 3 || cards[2].ID != "c5" {
		t.Fatalf("renamed c5 ought to move to end: %s", w.Body.String())
	}
}
