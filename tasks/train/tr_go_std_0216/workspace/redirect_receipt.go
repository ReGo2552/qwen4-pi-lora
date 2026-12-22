package redirectreceipt

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type receiptTrip func(*http.Request) (*http.Response, error)

func (f receiptTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func FollowAtMost(n int) func(*http.Request, []*http.Request) error {
	return func(_ *http.Request, via []*http.Request) error {
		if len(via) > n {
			return fmt.Errorf("redirect budget exhausted")
		}
		return nil
	}
}

// RedirectReceipt is the entry point used by the local smoke tests.
func RedirectReceipt(raw string) (string, error) {

	w := strings.Fields(raw)
	if len(w) != 2 {
		return "", fmt.Errorf("need two integers")
	}
	n, e := strconv.Atoi(w[0])
	k, f := strconv.Atoi(w[1])
	if e != nil || f != nil || n < 0 || n > 25 || k < 0 || k > 25 {
		return "", fmt.Errorf("bad bounds")
	}
	visits := 0
	client := http.Client{Transport: receiptTrip(func(r *http.Request) (*http.Response, error) {
		visits++
		i, e := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/"))
		if e != nil {
			return nil, e
		}
		h := http.Header{}
		code := 200
		body := fmt.Sprintf("done:%d", i)
		if i < n {
			h.Set("Location", fmt.Sprintf("/%d", i+1))
			code = 302
			body = fmt.Sprintf("hop:%d", i)
		}
		return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	}), CheckRedirect: FollowAtMost(k)}
	res, e := client.Get("http://fixture.invalid/0")
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	s, e := io.ReadAll(res.Body)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%d %s %d", res.StatusCode, s, visits), nil
}
