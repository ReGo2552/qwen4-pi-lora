package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func TestPartOrderAndEmptyAppendix(t *testing.T) {
	for _, tc := range []struct {
		keys []string
		text string
		want int
	}{{[]string{"appendix", "summary"}, "A\r\nёлка+&", 200}, {[]string{"summary", "appendix"}, "", 200}, {[]string{"summary"}, "", 400}, {[]string{"appendix"}, "content", 400}} {
		var b bytes.Buffer
		mw := multipart.NewWriter(&b)
		for _, key := range tc.keys {
			v := tc.text
			if key == "summary" {
				v = "{\"title\":\"Обложка\"}"
			}
			p, e := mw.CreateFormFile(key, key+".dat")
			if e != nil {
				t.Fatal(e)
			}
			p.Write([]byte(v))
		}
		mw.Close()
		r := httptest.NewRequest("POST", "/api/proof", &b)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		makeService().ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatal(w.Code, w.Body.String())
		}
		if tc.want == 200 {
			var data struct {
				Title, Text string
				Bytes       int
			}
			e := json.Unmarshal(w.Body.Bytes(), &data)
			if e != nil || data.Title != "Обложка" || data.Text != tc.text || data.Bytes != len(tc.text) {
				t.Fatal(data, e)
			}
		}
	}
}
