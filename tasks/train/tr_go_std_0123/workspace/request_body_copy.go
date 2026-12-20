package requestbodycopy

import (
	"fmt"
	"io"
	"net/http"
)

func CopyBody(r *http.Request) ([]byte, error) {
	if r.Body == nil || r.Body == http.NoBody {
		return []byte{}, nil
	}
	if r.GetBody == nil {
		return nil, fmt.Errorf("non-repeatable body")
	}
	stream, e := r.GetBody()
	if e != nil {
		return nil, e
	}
	defer stream.Close()
	b, e := io.ReadAll(r.Body)
	if e != nil {
		return nil, e
	}
	return b, nil
}
