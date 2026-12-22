package muxlabelcopy

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

func PreviewDispatch(req *http.Request) string {
	sub := req.WithContext(req.Context())
	sub.SetPathValue("sheet", sub.PathValue("sheet")+".proof")
	return sub.PathValue("tray") + "|" + sub.PathValue("sheet") + "|" + req.PathValue("sheet")
}

// MuxLabelCopy is the entry point used by the local smoke tests.
func MuxLabelCopy(raw string) (string, error) {

	if !strings.HasPrefix(raw, "/") || strings.ContainsAny(raw, "\n\r") {
		return "", fmt.Errorf("path required")
	}
	u, e := url.ParseRequestURI(raw)
	if e != nil {
		return "", e
	}
	req := httptest.NewRequest("GET", u.String(), nil)
	w := httptest.NewRecorder()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /studio/{tray}/{sheet}", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, PreviewDispatch(r)) })
	mux.ServeHTTP(w, req)
	if w.Code != 200 {
		return "", fmt.Errorf("unmatched route")
	}
	return w.Body.String(), nil
}
