package main

import (
	"encoding/xml"
	"net/http/httptest"
	"testing"
)

func TestPlumInk(t *testing.T) {
	w := httptest.NewRecorder()
	makeService().ServeHTTP(w, httptest.NewRequest("GET", "/api/card.svg?tone=plum", nil))
	var svg struct {
		Rect struct {
			Fill string `xml:"fill,attr"`
		} `xml:"rect"`
	}
	if err := xml.Unmarshal(w.Body.Bytes(), &svg); err != nil || svg.Rect.Fill != "#7d4561" {
		t.Fatalf("plum SVG: %d %s", w.Code, w.Body.String())
	}
}
