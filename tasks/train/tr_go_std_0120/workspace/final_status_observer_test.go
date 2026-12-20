package finalstatusobserver

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func FinalStatusObserver(raw string) (string, error) {

	count, status := 0, -1
	h := Observe(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, s := range strings.Fields(raw) {
			if s == "body" {
				_, _ = io.WriteString(w, "ok")
			} else {
				n, _ := strconv.Atoi(s)
				w.WriteHeader(n)
			}
		}
	}), func(n int) { count++; status = n })
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	return fmt.Sprintf("%d:%d", count, status), nil

}
func TestRegularEarlyHints(t *testing.T) {
	input := "103 204"
	got, err := FinalStatusObserver(input)
	if err != nil {
		t.Fatalf("early hints: %v", err)
	}
	const expected = "1:204"
	if got != expected {
		t.Errorf("early hints: got %q; want %q", got, expected)
	}
}

func TestRegularSwitchTerminal(t *testing.T) {
	input := "101 202"
	got, err := FinalStatusObserver(input)
	if err != nil {
		t.Fatalf("switch terminal: %v", err)
	}
	const expected = "1:101"
	if got != expected {
		t.Errorf("switch terminal: got %q; want %q", got, expected)
	}
}

func TestRegularDefault(t *testing.T) {
	input := ""
	got, err := FinalStatusObserver(input)
	if err != nil {
		t.Fatalf("default: %v", err)
	}
	const expected = "1:200"
	if got != expected {
		t.Errorf("default: got %q; want %q", got, expected)
	}
}
