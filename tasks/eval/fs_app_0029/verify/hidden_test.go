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
	}{{map[string]string{"after": "5", "route": "*"}, []string{"8:Quay", "13:Grove", "21:Bay"}}, {map[string]string{"after": "", "route": "blue"}, []string{"2:North", "8:Quay", "13:Grove"}}, {map[string]string{"after": "12", "route": "gold"}, []string{"21:Bay"}}, {map[string]string{"after": "8", "route": "unknown"}, []string{}}} {
		q := url.Values{}
		for k, v := range tc.p {
			q.Set(k, v)
		}
		rr := httptest.NewRecorder()
		Routes().ServeHTTP(rr, httptest.NewRequest("GET", "/events/arrivals"+"?"+q.Encode(), nil))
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
			case "arrival":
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
func TestResumeWithHeader(t *testing.T) {
	r := httptest.NewRequest("GET", "/events/arrivals?after=0&route=blue", nil)
	r.Header.Set("Last-Event-ID", "5")
	w := httptest.NewRecorder()
	Routes().ServeHTTP(w, r)
	raw := strings.ReplaceAll(w.Body.String(), "\r\n", "\n")
	blocks := strings.Split(strings.TrimSpace(raw), "\n\n")
	ids := []string{}
	payload := []string{}
	for _, block := range blocks {
		var id, text, typ string
		for _, line := range strings.Split(block, "\n") {
			k, v, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			v = strings.TrimPrefix(v, " ")
			switch k {
			case "id":
				id = v
			case "event":
				typ = v
			case "data":
				text = v
			}
		}
		if typ == "arrival" {
			var val string
			if e := json.Unmarshal([]byte(text), &val); e != nil {
				t.Fatal(e)
			}
			ids = append(ids, id)
			payload = append(payload, val)
		}
	}
	if !reflect.DeepEqual(ids, []string{"8", "13"}) || !reflect.DeepEqual(payload, []string{"8:Quay", "13:Grove"}) {
		t.Errorf("resume header, ids=%q payload=%q", ids, payload)
	}
}
