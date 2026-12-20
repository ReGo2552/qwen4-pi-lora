package main

import (
	"html/template"
	"net/http"
)

var proofPage = template.Must(template.New("sheet").Parse("<!doctype html><html lang=\"ru\"><head>\n<meta charset=\"UTF-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n<title>{{.}}</title><link rel=\"icon\" href=\"data:,\"><script defer src=\"/proof-frame.js\"></script>\n</head><body style=\"font-family:system-ui;margin:1rem\"><h2 id=\"sheet\">{{.}}</h2>\n<button type=\"button\" id=\"attach\">Подключить палитру</button><p id=\"received\" role=\"status\">waiting</p></body></html>"))

func init() {
	mount = func(m *http.ServeMux) {
		titles := map[string]string{"linen": "Лён", "vellum": "Лён"}
		m.HandleFunc("GET /frames/{paper}", func(w http.ResponseWriter, r *http.Request) {
			title, ok := titles[r.PathValue("paper")]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			proofPage.Execute(w, title)
		})
	}
}
