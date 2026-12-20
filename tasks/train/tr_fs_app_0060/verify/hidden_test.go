package main

import (
	"encoding/xml"
	"mime"
	"net/http/httptest"
	"testing"
)

func TestTwoRealImages(t *testing.T) {
	h := makeService()
	for k, color := range map[string]string{"lake": "#29888b", "plum": "#7d4561"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/card.svg?tone="+k, nil))
		var x struct {
			XMLName xml.Name
			Width   string `xml:"width,attr"`
			Height  string `xml:"height,attr"`
			Rect    struct {
				Fill string `xml:"fill,attr"`
			} `xml:"rect"`
		}
		mimeType, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type"))
		if w.Code != 200 || mimeType != "image/svg+xml" || xml.Unmarshal(w.Body.Bytes(), &x) != nil || x.XMLName.Local != "svg" || x.Width != "24" || x.Height != "14" || x.Rect.Fill != color {
			t.Fatal(k, w.Header(), w.Body.String())
		}
	}
}
