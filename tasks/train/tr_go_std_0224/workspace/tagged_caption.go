package taggedcaption

import (
	"encoding/asn1"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

// TaggedCaption is the entry point used by the local smoke tests.
func TaggedCaption(raw string) (string, error) {

	rawBytes, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	var seq asn1.RawValue
	tail, e := asn1.Unmarshal(rawBytes, &seq)
	if e != nil || len(tail) != 0 || seq.Class != 0 || seq.Tag != 16 || !seq.IsCompound {
		return "", fmt.Errorf("bad envelope")
	}
	buf := seq.Bytes
	seen := [2]bool{}
	title := ""
	pos := 0
	for len(buf) > 0 {
		var v asn1.RawValue
		buf, e = asn1.Unmarshal(buf, &v)
		if e != nil || v.Class != 2 || v.IsCompound || v.Tag > 1 || seen[v.Tag] {
			return "", fmt.Errorf("invalid caption member")
		}
		seen[v.Tag] = true
		if v.Tag == 0 {
			if !utf8.Valid(v.Bytes) {
				return "", fmt.Errorf("invalid title")
			}
			title = string(v.Bytes)
		} else {
			if len(v.Bytes) != 1 {
				return "", fmt.Errorf("bad position")
			}
			pos = int(v.Bytes[0])
		}
	}
	if title == "" {
		return "", fmt.Errorf("missing caption")
	}
	return fmt.Sprintf("%d:%s", pos, title), nil
}
