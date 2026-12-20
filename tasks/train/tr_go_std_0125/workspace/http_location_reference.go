package httplocationreference

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func ResolveNext(base *url.URL, r *http.Response) (*url.URL, bool, error) {
	switch r.StatusCode {
	case 301, 302, 303, 307, 308:
	default:
		return nil, false, nil
	}
	values := r.Header.Values("Location")
	if len(values) < 1 || strings.TrimSpace(values[0]) == "" {
		return nil, false, fmt.Errorf("one Location required")
	}
	ref, e := url.Parse(values[0])
	if e != nil {
		return nil, false, e
	}
	return base.ResolveReference(ref), true, nil
}
