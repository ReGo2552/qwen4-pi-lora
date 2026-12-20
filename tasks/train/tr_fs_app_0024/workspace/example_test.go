package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"testing"
)

func TestPublishedProof(t *testing.T) {
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	mw.WriteField("summary", "{\"title\":\"Лист\"}")
	mw.WriteField("appendix", "Лист\nа")
	mw.Close()
	r := httptest.NewRequest("POST", "/api/proof", &b)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	makeService().ServeHTTP(w, r)
	var v struct{ Bytes int }
	json.Unmarshal(w.Body.Bytes(), &v)
	if w.Code != 200 || v.Bytes != len("Лист\nа") {
		t.Fatalf("expected UTF-8 receipt, status %d: %s", w.Code, w.Body.String())
	}
}
