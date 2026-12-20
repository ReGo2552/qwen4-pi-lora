package finalstatusobserver

import (
	"net/http"
)

type statusTap struct {
	http.ResponseWriter
	final int
}

func (t *statusTap) WriteHeader(code int) {
	if t.final == 0 && (code >= 100) {
		t.final = code
	}
	t.ResponseWriter.WriteHeader(code)
}
func (t *statusTap) Write(data []byte) (int, error) {
	if t.final == 0 {
		t.final = 200
	}
	return t.ResponseWriter.Write(data)
}
func Observe(next http.Handler, notify func(int)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tap := &statusTap{ResponseWriter: w}
		next.ServeHTTP(tap, r)
		result := tap.final
		if result == 0 {
			result = 200
		}
		notify(result)
	})
}
