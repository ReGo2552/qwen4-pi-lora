package ihexlinearmap

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

func IhexLinearMap(raw string) (string, error) {

	var high uint32
	mem := map[uint32]byte{}
	done := false
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		if done || s[0] != ':' {
			return "", fmt.Errorf("unexpected line")
		}
		p, e := hex.DecodeString(s[1:])
		if e != nil || len(p) < 5 || len(p) != int(p[0])+5 {
			return "", fmt.Errorf("record length")
		}
		var sum byte
		for _, x := range p {
			sum += x
		}
		if sum != 0 {
			return "", fmt.Errorf("record checksum")
		}
		addr := int(binary.BigEndian.Uint16(p[1:3]))
		data := p[4 : len(p)-1]
		switch p[3] {
		case 0:
			if addr+len(data) > 65536 {
				return "", fmt.Errorf("record wraps")
			}
			for i, x := range data {
				k := high | uint32(addr+i)
				if prev, seen := mem[k]; seen && prev != x {
					return "", fmt.Errorf("conflicting write")
				}
				mem[k] = x
			}
		case 1:
			if addr != 0 || len(data) != 0 {
				return "", fmt.Errorf("EOF shape")
			}
			done = true
		case 4:
			if addr != 0 || len(data) != 2 {
				return "", fmt.Errorf("base shape")
			}
			high |= uint32(binary.BigEndian.Uint16(data)) << 16
		default:
			return "", fmt.Errorf("unsupported record type")
		}
	}
	if !done {
		return "", fmt.Errorf("EOF required")
	}
	keys := make([]uint32, 0, len(mem))
	for k := range mem {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	var out []string
	for _, k := range keys {
		out = append(out, fmt.Sprintf("%08x=%02x", k, mem[k]))
	}
	return strings.Join(out, " "), nil

}
