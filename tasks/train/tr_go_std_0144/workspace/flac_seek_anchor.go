package flacseekanchor

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func FlacSeekAnchor(raw string) (string, error) {

	h, body, ok := strings.Cut(raw, "\n")
	if !ok {
		return "", fmt.Errorf("target and table required")
	}
	target, e := strconv.ParseUint(h, 10, 64)
	if e != nil {
		return "", e
	}
	b, e := hex.DecodeString(strings.TrimSpace(body))
	if e != nil || len(b)%18 != 0 {
		return "", fmt.Errorf("bad table")
	}
	answer := "start"
	var prev uint64
	seen := false
	for len(b) > 0 {
		sample := binary.BigEndian.Uint64(b)
		offset := binary.BigEndian.Uint64(b[8:])
		frames := binary.BigEndian.Uint16(b[16:])
		b = b[18:]
		if sample == math.MaxUint64 {
			continue
		}
		if seen && sample <= prev || frames == 0 {
			return "", fmt.Errorf("invalid point")
		}
		seen = true
		prev = sample
		if sample < target {
			answer = fmt.Sprintf("%d@%d+%d", sample, offset, frames)
		}
	}
	return answer, nil

}
