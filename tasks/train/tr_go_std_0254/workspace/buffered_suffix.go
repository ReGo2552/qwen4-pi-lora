package bufferedsuffix

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func ReadHeaderAndTail(src io.Reader) (string, io.Reader, error) {
	dec := json.NewDecoder(src)
	var h struct{ Kind string }
	if e := dec.Decode(&h); e != nil {
		return "", nil, e
	}
	if h.Kind == "" {
		return "", nil, fmt.Errorf("kind required")
	}
	return h.Kind, io.MultiReader(src), nil
}

// BufferedSuffix is the entry point used by the local smoke tests.
func BufferedSuffix(raw string) (string, error) {

	k, r, e := ReadHeaderAndTail(strings.NewReader(raw))
	if e != nil {
		return "", e
	}
	b, e := io.ReadAll(r)
	if e != nil {
		return "", e
	}
	return k + "|" + hex.EncodeToString(b), nil
}
