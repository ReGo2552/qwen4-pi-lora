package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func init() {
	mount = func(m *http.ServeMux) {
		m.HandleFunc("POST /api/projection", func(w http.ResponseWriter, r *http.Request) {
			b, e := io.ReadAll(r.Body)
			if e != nil {
				http.Error(w, "read body", 400)
				return
			}
			text := string(b)
			if strings.TrimSpace(text) == "" {
				w.WriteHeader(http.StatusOK)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"text": text})
		})
	}
}
