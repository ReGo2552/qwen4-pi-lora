package literalmimepart

import (
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
)

// LiteralMimePart is the entry point used by the local smoke tests.
func LiteralMimePart(raw string) (string, error) {

	boundary, payload, ok := strings.Cut(raw, "\n")
	if !ok || boundary == "" {
		return "", fmt.Errorf("missing boundary")
	}
	mr := multipart.NewReader(strings.NewReader(payload), boundary)
	for {
		p, e := mr.NextPart()
		if e != nil {
			if e == io.EOF {
				return "", fmt.Errorf("document part absent")
			}
			return "", e
		}
		if strings.TrimSpace(p.Header.Get("Content-ID")) != "<document>" {
			p.Close()
			continue
		}
		b, e := io.ReadAll(p)
		p.Close()
		if e != nil {
			return "", e
		}
		return strings.ToLower(p.Header.Get("Content-Transfer-Encoding")) + "|" + hex.EncodeToString(b), nil
	}
}
