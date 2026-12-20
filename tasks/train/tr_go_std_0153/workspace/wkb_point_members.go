package wkbpointmembers

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

func WkbPointMembers(raw string) (string, error) {

	data, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	order := func(b byte) (binary.ByteOrder, error) {
		switch b {
		case 0:
			return binary.BigEndian, nil
		case 1:
			return binary.LittleEndian, nil
		default:
			return nil, fmt.Errorf("bad WKB endian flag")
		}
	}
	if len(data) < 9 {
		return "", io.ErrUnexpectedEOF
	}
	header, e := order(data[0])
	if e != nil || header.Uint32(data[1:]) != 4 {
		return "", fmt.Errorf("MultiPoint required")
	}
	count := header.Uint32(data[5:])
	if count > 4096 || len(data) != 9+int(count)*21 {
		return "", fmt.Errorf("point count mismatch")
	}
	data = data[9:]
	var texts []string
	for len(data) > 0 {
		child, e := order(data[0])
		if e != nil || child.Uint32(data[1:]) != 1 {
			return "", fmt.Errorf("invalid point member")
		}
		var xy []string
		for _, at := range []int{5, 13} {
			v := math.Float64frombits(header.Uint64(data[at:]))
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return "", fmt.Errorf("non-finite coordinate")
			}
			xy = append(xy, strconv.FormatFloat(v, 'g', -1, 64))
		}
		texts = append(texts, strings.Join(xy, ","))
		data = data[21:]
	}
	return strings.Join(texts, " "), nil

}
