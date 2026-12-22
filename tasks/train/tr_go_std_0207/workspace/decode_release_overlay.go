package releaseoverlay

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

type document struct {
	Runtime           int
	Manifest, Request string
	Entries           []string
	multi             bool
}

func decodeReleaseOverlay(raw string) (document, error) {
	var d document
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&d); e != nil {
		return d, e
	}
	var extra any
	if e := dec.Decode(&extra); e != io.EOF {
		return d, fmt.Errorf("extra data after document")
	}

	if d.Runtime < 8 || !fs.ValidPath(d.Request) || d.Request == "." {
		return d, fmt.Errorf("invalid runtime or lookup path")
	}
	seen := map[string]bool{}
	for _, p := range d.Entries {
		if !fs.ValidPath(p) || p == "." || seen[p] {
			return d, fmt.Errorf("invalid archive path")
		}
		seen[p] = true
	}
	headers := map[string]string{}
	last := ""
	for _, row := range strings.Split(strings.ReplaceAll(d.Manifest, "\r\n", "\n"), "\n") {
		if row == "" {
			continue
		}
		if row[0] == ' ' {
			if last == "" {
				return d, fmt.Errorf("orphan continuation")
			}
			headers[last] += row[1:]
			continue
		}
		k, v, ok := strings.Cut(row, ": ")
		if !ok {
			return d, fmt.Errorf("manifest header")
		}
		last = strings.ToLower(k)
		headers[last] = v
	}
	d.multi = strings.EqualFold(headers["multi-release"], "true")
	return d, nil
}
