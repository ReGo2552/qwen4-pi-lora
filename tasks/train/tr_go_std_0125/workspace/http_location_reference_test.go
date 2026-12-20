package httplocationreference

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func HttpLocationReference(raw string) (string, error) {

	parts := strings.Split(raw, "|")
	n, _ := strconv.Atoi(parts[0])
	base, _ := url.Parse("https://example.test/a/page?old=1")
	resp := &http.Response{StatusCode: n, Header: http.Header{}}
	for _, v := range parts[1:] {
		resp.Header.Add("Location", v)
	}
	next, ok, e := ResolveNext(base, resp)
	if e != nil {
		return "", e
	}
	if !ok {
		return "stay", nil
	}
	if base.Path != "/a/page" {
		return "", fmt.Errorf("base mutated")
	}
	return next.String(), nil

}
func TestRegularTwoDestinations(t *testing.T) {
	input := "302|a|b"
	got, err := HttpLocationReference(input)
	if err == nil {
		t.Fatalf("invalid two destinations: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestRegularParent(t *testing.T) {
	input := "303|../p"
	got, err := HttpLocationReference(input)
	if err != nil {
		t.Fatalf("parent: %v", err)
	}
	const expected = "https://example.test/p"
	if got != expected {
		t.Errorf("parent: got %q; want %q", got, expected)
	}
}

func TestRegularNotModified(t *testing.T) {
	input := "304|/p"
	got, err := HttpLocationReference(input)
	if err != nil {
		t.Fatalf("not modified: %v", err)
	}
	const expected = "stay"
	if got != expected {
		t.Errorf("not modified: got %q; want %q", got, expected)
	}
}
