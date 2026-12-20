package hlsslicemanifest

import (
	"fmt"
	"strconv"
	"strings"
)

type clip struct {
	uri              string
	length, start    int64
	whole, automatic bool
}

func number(s string) (int64, error) {
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return 0, fmt.Errorf("decimal required")
	}
	return strconv.ParseInt(s, 10, 64)
}

func parseHlsSliceManifest(raw string) ([]clip, error) {

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "#EXTM3U" {
		return nil, fmt.Errorf("no HLS header")
	}
	var out []clip
	var pending *clip
	for _, line := range lines[1:] {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		if v, ok := strings.CutPrefix(s, "#EXT-X-BYTERANGE:"); ok {
			if pending != nil {
				return nil, fmt.Errorf("range without URI")
			}
			n, o, explicit := strings.Cut(v, "@")
			size, e := number(n)
			if e != nil || size <= 0 {
				return nil, fmt.Errorf("invalid size")
			}
			pending = &clip{length: size, automatic: !explicit || o == "0"}
			if explicit {
				off, e := number(o)
				if e != nil {
					return nil, e
				}
				pending.start = off
			}
			continue
		}
		if strings.HasPrefix(s, "#") {
			continue
		}
		if pending == nil {
			out = append(out, clip{uri: s, whole: true})
		} else {
			pending.uri = s
			out = append(out, *pending)
			pending = nil
		}
	}
	if pending != nil {
		return nil, fmt.Errorf("dangling range")
	}
	return out, nil

}
