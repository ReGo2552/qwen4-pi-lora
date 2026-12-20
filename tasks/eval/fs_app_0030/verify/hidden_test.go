package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestFiniteStream(t *testing.T) {
	for _, tc := range []struct {
		p    map[string]string
		want []string
	}{{map[string]string{"from": "8", "through": "10"}, []string{"8 A:hands", "8 B:echo", "10 A:song"}}, {map[string]string{"from": "1", "through": "3"}, []string{"1 A:open", "3 B:light"}}, {map[string]string{"from": "9", "through": "8"}, []string{}}, {map[string]string{"from": "12", "through": "12"}, []string{"12 B:close"}}} {
		q := url.Values{}
		for k, v := range tc.p {
			q.Set(k, v)
		}
		rr := httptest.NewRecorder()
		Routes().ServeHTTP(rr, httptest.NewRequest("GET", "/events/festival"+"?"+q.Encode(), nil))
		if rr.Code != 200 || !strings.HasPrefix(rr.Header().Get("Content-Type"), "text/event-stream") {
			t.Fatalf("not SSE: %v %v", rr.Code, rr.Header())
		}
		frames := strings.Split(strings.TrimSpace(strings.ReplaceAll(rr.Body.String(), "\r\n", "\n")), "\n\n")
		out := []string{}
		end := false
		for i, frame := range frames {
			event := ""
			payload := []string{}
			for _, line := range strings.Split(frame, "\n") {
				field, value, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				value = strings.TrimPrefix(value, " ")
				switch field {
				case "event":
					event = value
				case "data":
					payload = append(payload, value)
				}
			}
			switch event {
			case "cue":
				var s string
				if e := json.Unmarshal([]byte(strings.Join(payload, "\n")), &s); e != nil {
					t.Fatal(e)
				}
				out = append(out, s)
			case "done":
				if i != len(frames)-1 || len(payload) == 0 {
					t.Errorf("misplaced done frame")
				}
				end = true
			default:
				t.Errorf("unexpected event %q", event)
			}
		}
		if !end || !reflect.DeepEqual(out, tc.want) {
			t.Errorf("%v: got %q end %v want %q", tc.p, out, end, tc.want)
		}
	}
}
