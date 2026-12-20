package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExport(t *testing.T) {
	for _, tc := range []struct {
		p    map[string]string
		want []string
	}{{map[string]string{"lines": "2028-02-29|Tea, ink; class"}, []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Studio//Calendar//EN", "BEGIN:VEVENT", "DTSTART;VALUE=DATE:20280229", "DTEND;VALUE=DATE:20280301", "SUMMARY:Tea\\, ink\\; class", "END:VEVENT", "END:VCALENDAR"}}, {map[string]string{"lines": "2027-12-31|A\\B\nnotaday|skip"}, []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Studio//Calendar//EN", "BEGIN:VEVENT", "DTSTART;VALUE=DATE:20271231", "DTEND;VALUE=DATE:20280101", "SUMMARY:A\\\\B", "END:VEVENT", "END:VCALENDAR"}}, {map[string]string{"lines": "oops"}, []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Studio//Calendar//EN", "END:VCALENDAR"}}} {
		b, _ := json.Marshal(tc.p)
		rr := httptest.NewRecorder()
		Routes().ServeHTTP(rr, httptest.NewRequest("POST", "/export/calendar", bytes.NewReader(b)))
		want := ""
		for _, line := range tc.want {
			want += line + "\n"
		}
		if rr.Code != 200 || strings.SplitN(rr.Header().Get("Content-Type"), ";", 2)[0] != "text/calendar" || rr.Body.String() != want {
			t.Errorf("%v: status=%d type=%s body=%q want %q", tc.p, rr.Code, rr.Header().Get("Content-Type"), rr.Body.String(), want)
		}
	}
}
