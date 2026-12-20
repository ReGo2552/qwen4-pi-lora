package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const rootPath = "/api/gauges"

type publicView struct {
	Rev  int      `json:"rev"`
	Rows []string `json:"rows"`
}
type example struct {
	Commands []string
	Want     []string
}

func fixture[T any](s string) T {
	var x T
	if err := json.Unmarshal([]byte(s), &x); err != nil {
		panic(err)
	}
	return x
}

var initial = fixture[[]string](`["north n=0 median=- span=-", "south n=0 median=- span=-", "window=2"]`)
var script = fixture[[]example](`[{"Commands": ["sample north 7 11", "sample north 1 -3", "sample north 4 5"], "Want": ["north n=2 median=5 span=4..7", "south n=0 median=- span=-", "window=2"]}, {"Commands": ["sample north 4 20", "window 3", "sample south 8 -1"], "Want": ["north n=3 median=11 span=1..7", "south n=1 median=-1 span=8..8", "window=3"]}, {"Commands": ["erase north 1", "erase north 99"], "Want": null}, {"Commands": ["window 0"], "Want": null}, {"Commands": ["erase north 4"], "Want": ["north n=2 median=-3 span=1..7", "south n=1 median=-1 span=8..8", "window=3"]}]`)
var pulses = fixture[[][]string](`[["sample north 15 -2"], ["sample north 14 -1"], ["sample north 13 0"], ["sample north 12 1"], ["sample north 11 2"], ["sample north 10 3"]]`)

const track = "preview"

func req(h http.Handler, m, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(m, path, strings.NewReader(body))
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func sendAt(h http.Handler, suffix string, base int, cmd []string, nonce string) *httptest.ResponseRecorder {
	hds := map[string]string{"Content-Type": "application/json"}
	v := map[string]any{"commands": cmd}
	if track == "etag" {
		hds["If-Match"] = fmt.Sprintf(`"%d"`, base)
	} else {
		v["base"] = base
	}
	if track == "retry" {
		hds["X-Batch-ID"] = nonce
	}
	b, _ := json.Marshal(v)
	return req(h, "POST", rootPath+suffix, string(b), hds)
}
func writeAt(h http.Handler, base int, cmd []string, nonce string) *httptest.ResponseRecorder {
	return sendAt(h, "/batch", base, cmd, nonce)
}
func val(t *testing.T, w *httptest.ResponseRecorder, want int) publicView {
	t.Helper()
	if w.Code != want {
		t.Fatalf("HTTP %d, want %d: %s", w.Code, want, w.Body.String())
	}
	var v publicView
	if want == 200 {
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v.Rows == nil {
			t.Fatalf("snapshot: %s (%v)", w.Body.String(), err)
		}
	}
	return v
}
func check(t *testing.T, v publicView, rev int, rows []string) {
	t.Helper()
	if v.Rev != rev || !reflect.DeepEqual(v.Rows, rows) {
		t.Fatalf("revision %d rows %#v; want %d %#v", v.Rev, v.Rows, rev, rows)
	}
}
func getAt(h http.Handler) *httptest.ResponseRecorder { return req(h, "GET", rootPath, "", nil) }
func TestDomainTransactions(t *testing.T) {
	h := Routes()
	want := initial
	rev := 0
	check(t, val(t, getAt(h), 200), rev, want)
	for i, c := range script {
		r := writeAt(h, rev, c.Commands, fmt.Sprint("script", i))
		if c.Want == nil {
			val(t, r, 422)
		} else {
			rev++
			want = c.Want
			check(t, val(t, r, 200), rev, want)
		}
		check(t, val(t, getAt(h), 200), rev, want)
	}
}
func TestMalformedAndAtomic(t *testing.T) {
	h := Routes()
	for _, part := range []string{"{", "{}", "[]", "null"} {
		r := req(h, "POST", rootPath+"/batch", part, map[string]string{"If-Match": `"0"`, "X-Batch-ID": "bad"})
		val(t, r, 400)
	}
	val(t, writeAt(h, 0, []string{}, "empty"), 400)
	long := make([]string, 17)
	for i := range long {
		long[i] = pulses[0][0]
	}
	val(t, writeAt(h, 0, long, "long"), 400)
	var prefix []string
	for _, stage := range script {
		if stage.Want != nil && !reflect.DeepEqual(stage.Want, initial) {
			prefix = stage.Commands
			break
		}
	}
	if len(prefix) == 0 {
		t.Fatal("missing nontrivial scenario")
	}
	val(t, writeAt(h, 0, append(append([]string{}, prefix...), "unrecognized"), "partial"), 422)
	check(t, val(t, getAt(h), 200), 0, initial)
	val(t, writeAt(h, 88, pulses[0], "stale"), 409)
	for _, s := range []string{"-1", "bad", "2"} {
		val(t, req(h, "GET", rootPath+"/events?after="+s, "", nil), 400)
	}
}

type frame struct {
	ID, Event string
	Data      publicView
}

func replay(t *testing.T, h http.Handler, after int) []frame {
	t.Helper()
	r := req(h, "GET", rootPath+"/events?after="+strconv.Itoa(after), "", nil)
	if r.Code != 200 || !strings.HasPrefix(r.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("SSE status/type: %d %v", r.Code, r.Header())
	}
	var all []frame
	for _, block := range strings.Split(strings.ReplaceAll(r.Body.String(), "\r", ""), "\n\n") {
		var f frame
		have := false
		for _, line := range strings.Split(block, "\n") {
			k, v, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			v = strings.TrimLeft(v, " ")
			switch k {
			case "id":
				f.ID = v
			case "event":
				f.Event = v
			case "data":
				if err := json.Unmarshal([]byte(v), &f.Data); err != nil {
					t.Fatal(err)
				}
				have = true
			}
		}
		if have {
			all = append(all, f)
		}
	}
	return all
}
func TestHistoricalStream(t *testing.T) {
	h := Routes()
	expected := []publicView{}
	if a := replay(t, h, 0); len(a) != 0 {
		t.Fatal("uncommitted event", a)
	}
	for i, c := range pulses {
		v := val(t, writeAt(h, i, c, fmt.Sprint("pulse", i)), 200)
		expected = append(expected, v)
	}
	frames := replay(t, h, 2)
	if len(frames) != 4 {
		t.Fatalf("retention boundary: %v", frames)
	}
	for i, f := range frames {
		v := expected[i+2]
		if f.ID != strconv.Itoa(v.Rev) || f.Event != "snapshot" || !reflect.DeepEqual(f.Data, v) {
			t.Fatalf("historical frame %d: %#v want %#v", i, f, v)
		}
	}
	for _, old := range []int{0, 1} {
		f := replay(t, h, old)
		if len(f) != 1 || f[0].ID != "6" || f[0].Event != "reset" || !reflect.DeepEqual(f[0].Data, expected[5]) {
			t.Fatalf("stale cursor %d: %#v", old, f)
		}
	}
	if len(replay(t, h, 6)) != 0 {
		t.Fatal("caught-up cursor replays data")
	}
}
func TestOneWinner(t *testing.T) {
	h := Routes()
	const n = 18
	start := make(chan struct{})
	results := make(chan int, n)
	var g sync.WaitGroup
	for i := 0; i < n; i++ {
		g.Add(1)
		go func(i int) { defer g.Done(); <-start; results <- writeAt(h, 0, pulses[0], fmt.Sprint("racer", i)).Code }(i)
	}
	for i := 0; i < 6; i++ {
		g.Add(1)
		go func() {
			defer g.Done()
			<-start
			for j := 0; j < 20; j++ {
				_ = getAt(h)
				_ = req(h, "GET", rootPath+"/events?after=0", "", nil)
			}
		}()
	}
	close(start)
	g.Wait()
	close(results)
	won := 0
	for code := range results {
		switch code {
		case 200:
			won++
		case 409:
		default:
			t.Fatalf("unexpected contention status %d", code)
		}
	}
	if won != 1 {
		t.Fatalf("%d peers committed base 0 (want 1)", won)
	}
	events := replay(t, h, 0)
	if len(events) != 1 || events[0].Data.Rev != 1 {
		t.Fatalf("one commit should emit one frame: %#v", events)
	}
}
func TestSpecialProtocol(t *testing.T) {
	h := Routes()
	switch track {
	case "etag":
		r := getAt(h)
		if r.Header().Get("ETag") != `"0"` {
			t.Fatal("missing initial ETag")
		}
		cold := req(h, "GET", rootPath, "", map[string]string{"If-None-Match": `"0"`})
		if cold.Code != 304 || cold.Body.Len() != 0 {
			t.Fatal("not modified must be bodyless 304", cold.Code)
		}
		u := writeAt(h, 0, pulses[0], "tag")
		v := val(t, u, 200)
		if u.Header().Get("ETag") != `"1"` {
			t.Fatal("updated ETag", u.Header())
		}
		stale := req(h, "GET", rootPath, "", map[string]string{"If-None-Match": `"0"`})
		check(t, val(t, stale, 200), 1, v.Rows)
		val(t, req(h, "POST", rootPath+"/batch", `{"commands":["x"]}`, nil), 400)
	case "preview":
		c := sendAt(h, "/preview", 0, pulses[0], "p")
		a := val(t, c, 200)
		check(t, val(t, getAt(h), 200), 0, initial)
		if len(replay(t, h, 0)) != 0 {
			t.Fatal("preview leaked into journal")
		}
		v := val(t, writeAt(h, 0, pulses[0], "c"), 200)
		check(t, a, v.Rev, v.Rows)
		val(t, sendAt(h, "/preview", 0, pulses[1], "stale"), 409)
	case "retry":
		a := val(t, writeAt(h, 0, pulses[0], "same"), 200)
		val(t, writeAt(h, 1, pulses[1], "next"), 200)
		b := val(t, writeAt(h, 0, pulses[0], "same"), 200)
		check(t, b, a.Rev, a.Rows)
		val(t, writeAt(h, 0, pulses[1], "same"), 409)
		if len(replay(t, h, 0)) != 2 {
			t.Fatal("a retried request advanced the journal")
		}
		val(t, writeAt(h, 2, pulses[2], ""), 400)
	default:
		v := val(t, writeAt(h, 0, pulses[0], "valid"), 200)
		val(t, writeAt(h, 0, pulses[1], "stale"), 409)
		check(t, val(t, getAt(h), 200), 1, v.Rows)
	}
}
