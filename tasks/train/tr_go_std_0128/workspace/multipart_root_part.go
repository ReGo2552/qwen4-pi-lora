package multipartrootpart

import (
	"fmt"
	"io"
	"mime/multipart"
	"strings"
)

func RelatedRoot(src io.Reader, boundary, start string) (string, error) {
	r := multipart.NewReader(src, boundary)
	var result string
	found := false
	idx := 0
	for {
		part, e := r.NextPart()
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", e
		}
		id := strings.TrimSpace(part.Header.Get("Content-ID"))
		if strings.HasPrefix(id, "<") && strings.HasSuffix(id, ">") {
			id = id[1 : len(id)-1]
		}
		use := idx == 0 || start != "" && id == start
		idx++
		if use {
			if found {
				return "", fmt.Errorf("duplicate root id")
			}
			b, err := io.ReadAll(part)
			if err != nil {
				return "", err
			}
			result = string(b)
			found = true
		} else {
			if _, err := io.Copy(io.Discard, part); err != nil {
				return "", err
			}
		}
	}
	if !found {
		return "", fmt.Errorf("missing root")
	}
	return result, nil
}
