package ogglacebook

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
)

type page struct {
	stream, seq  uint32
	continuation bool
	segments     []byte
}

func parseOggLaceBook(raw string) ([]page, error) {

	data, e := base64.StdEncoding.DecodeString(raw)
	if e != nil {
		return nil, e
	}
	var out []page
	for len(data) > 0 {
		if len(data) < 27 || string(data[:4]) != "OggS" || data[4] != 0 {
			return nil, fmt.Errorf("invalid Ogg header")
		}
		count := int(data[26])
		if len(data) < 27+count {
			return nil, fmt.Errorf("short lacing table")
		}
		end := 27 + count
		lacing := data[27:end]
		for _, sz := range lacing {
			end += int(sz)
		}
		if end > len(data) {
			return nil, fmt.Errorf("short page body")
		}
		p := page{stream: binary.LittleEndian.Uint32(data[14:18]), seq: binary.LittleEndian.Uint32(data[18:22]), continuation: data[5] == 1, segments: lacing}
		if len(out) > 0 {
			last := out[len(out)-1]
			if p.stream != last.stream || p.seq != last.seq+1 {
				return nil, fmt.Errorf("stream or sequence changed")
			}
		}
		out = append(out, p)
		data = data[end:]
	}
	return out, nil

}
