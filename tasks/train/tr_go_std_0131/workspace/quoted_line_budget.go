package quotedlinebudget

import (
	"fmt"
	"io"
	"mime/quotedprintable"
)

func PreviewQuoted(src io.Reader, limit int) (string, error) {
	if limit < 0 || limit > 65536 {
		return "", fmt.Errorf("limit outside range")
	}
	d := quotedprintable.NewReader(src)
	b, e := io.ReadAll(io.LimitReader(d, int64(limit)))
	if e != nil {
		return "", e
	}
	if len(b) > limit {
		return "", fmt.Errorf("decoded text exceeds limit")
	}
	return string(b), nil
}
