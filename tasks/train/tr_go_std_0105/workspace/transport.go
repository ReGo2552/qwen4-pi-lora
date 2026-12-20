package clockedbuscapture

import (
	"io"
	"net/http"
	"strconv"
)

// Handler provides the same report to the offline HTTP inspector and printer.
// POST reads a document; GET and HEAD take a single doc query parameter.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/inspect" {
			http.NotFound(w, r)
			return
		}
		var input string
		switch r.Method {
		case http.MethodPost:
			body, err := io.ReadAll(io.LimitReader(r.Body, 1048577))
			if err != nil || len(body) > 1048576 {
				http.Error(w, "unreadable document", http.StatusBadRequest)
				return
			}
			input = string(body)
		case http.MethodGet, http.MethodHead:
			docs := r.URL.Query()["doc"]
			if len(docs) != 1 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			input = docs[0]
		default:
			w.Header().Set("Allow", "GET, HEAD, POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		report, err := ClockedBusCapture(input)
		if err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Length", strconv.Itoa(len(report)))
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = io.WriteString(w, report)
		}
	})
}
