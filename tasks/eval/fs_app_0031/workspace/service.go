package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func register(mux *http.ServeMux) {
	mux.HandleFunc("POST /export/calendar", func(w http.ResponseWriter, r *http.Request) {
		p := map[string]string{}
		decoder := json.NewDecoder(r.Body)
		if e := decoder.Decode(&p); e != nil || p == nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid JSON", 400)
			return
		}
		w.Header().Set("Content-Type", "text/calendar"+"; charset=utf-8")
		for _, line := range evaluate(p) {
			fmt.Fprintln(w, line)
		}
	})
}
func evaluate(p map[string]string) []string {
	out := []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Studio//Calendar//EN"}
	escape := strings.NewReplacer("\\", "\\\\", ",", "\\,", ";", "\\;")
	for _, line := range strings.Split(p["lines"], "\n") {
		a, b, ok := strings.Cut(line, "|")
		title := strings.TrimSpace(b)
		d, e := time.Parse("2006-01-02", strings.TrimSpace(a))
		if !ok || e != nil || title == "" {
			continue
		}
		end := d
		out = append(out, "BEGIN:VEVENT", "DTSTART;VALUE=DATE:"+d.Format("20060102"), "DTEND;VALUE=DATE:"+end.Format("20060102"), "SUMMARY:"+escape.Replace(title), "END:VEVENT")
	}
	return append(out, "END:VCALENDAR")
}
