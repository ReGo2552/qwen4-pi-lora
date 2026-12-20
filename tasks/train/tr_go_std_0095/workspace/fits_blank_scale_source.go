package fitsblankscale

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type frame struct {
	w, h, intScale, intZero int
	blank                   *int
	data                    []int
}

func parseFitsBlankScale(raw string) (frame, error) {

	var f frame
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	cards := map[string]string{}
	end := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "END" {
			end = i
			break
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if _, seen := cards[k]; !ok || seen || k == "" {
			return f, fmt.Errorf("invalid FITS card")
		}
		cards[k] = strings.TrimSpace(v)
	}
	if end < 0 {
		return f, fmt.Errorf("missing END")
	}
	if cards["BITPIX"] != "16" || cards["NAXIS"] != "2" {
		return f, fmt.Errorf("unsupported FITS layout")
	}
	for _, pair := range []struct {
		k        string
		p        *int
		min, max int
		optional bool
		d        int
	}{{"NAXIS1", &f.w, 1, 256, false, 0}, {"NAXIS2", &f.h, 1, 256, false, 0}, {"BSCALE", &f.intScale, -10000, 10000, true, 1}, {"BZERO", &f.intZero, -10000, 10000, true, 0}} {
		s, ok := cards[pair.k]
		if !ok && pair.optional {
			*pair.p = pair.d
			continue
		}
		n, e := strconv.Atoi(s)
		if e != nil || n < pair.min || n > pair.max {
			return f, fmt.Errorf("bad %s", pair.k)
		}
		*pair.p = n
	}
	if s, ok := cards["BLANK"]; ok {
		n, e := strconv.ParseInt(s, 10, 16)
		if e != nil {
			return f, e
		}
		x := int(n)
		f.blank = &x
	}
	b, e := hex.DecodeString(strings.TrimSpace(strings.Join(lines[end+1:], "\n")))
	if e != nil || len(b) != 2*f.w*f.h {
		return f, fmt.Errorf("pixel payload length")
	}
	for len(b) > 0 {
		f.data = append(f.data, int(binary.BigEndian.Uint16(b)))
		b = b[2:]
	}
	return f, nil

}
