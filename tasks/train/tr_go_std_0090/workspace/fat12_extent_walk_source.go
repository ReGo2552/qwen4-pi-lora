package fatextentwalk

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type volume struct {
	first, length, size int
	next                []int
	blocks              [][]byte
}

func parseFat12ExtentWalk(raw string) (volume, error) {

	var v volume
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) < 3 {
		return v, fmt.Errorf("volume incomplete")
	}
	h := strings.Fields(lines[0])
	if len(h) != 2 {
		return v, fmt.Errorf("header")
	}
	var e error
	v.first, e = strconv.Atoi(h[0])
	if e != nil {
		return v, e
	}
	v.length, e = strconv.Atoi(h[1])
	if e != nil || v.length < 0 {
		return v, fmt.Errorf("invalid file length")
	}
	fat, e := hex.DecodeString(strings.TrimSpace(lines[1]))
	if e != nil {
		return v, e
	}
	for _, line := range lines[2:] {
		b, e := hex.DecodeString(strings.TrimSpace(line))
		if e != nil || len(b) == 0 || v.size != 0 && len(b) != v.size {
			return v, fmt.Errorf("cluster size mismatch")
		}
		v.size = len(b)
		v.blocks = append(v.blocks, b)
	}
	if len(v.blocks) > 4078 || v.length > v.size*len(v.blocks) {
		return v, fmt.Errorf("file larger than volume")
	}
	for i := 0; i < len(v.blocks)+2; i++ {
		off := i * 3 / 2
		if off+1 >= len(fat) {
			return v, fmt.Errorf("short FAT")
		}
		word := int(binary.LittleEndian.Uint16(fat[off : off+2]))
		if i%2 == 1 {
			word >>= 8
		}
		v.next = append(v.next, word&4095)
	}
	return v, nil

}
