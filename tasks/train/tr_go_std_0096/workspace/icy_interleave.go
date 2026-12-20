package icyinterleave

import (
	"fmt"
	"strings"
)

func describeIcyInterleave(doc []slot) (string, error) {

	var list []string
	for _, packet := range doc {
		s := packet.fields
		for len(s) > 0 {
			k, rest, ok := strings.Cut(s, "='")
			if !ok || k == "" || strings.ContainsAny(k, ";'\x00") {
				return "", fmt.Errorf("bad tag")
			}
			val, tail, ok := strings.Cut(rest, ";")
			if !ok {
				return "", fmt.Errorf("bad quoted value")
			}
			if k == "StreamTitle" && val != "" {
				list = append(list, fmt.Sprintf("%d=%s", packet.offset, val))
			}
			s = tail
		}
	}
	return strings.Join(list, ","), nil

}

// IcyInterleave validates a complete document before releasing the resulting report.
func IcyInterleave(raw string) (string, error) {
	doc, err := parseIcyInterleave(raw)
	if err != nil {
		return "", err
	}
	return describeIcyInterleave(doc)
}
