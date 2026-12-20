package elfnotedirectory

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

func ElfNoteDirectory(raw string) (string, error) {

	h, s, ok := strings.Cut(raw, "\n")
	if !ok {
		return "", fmt.Errorf("missing byte order")
	}
	var order binary.ByteOrder
	switch h {
	case "LE":
		order = binary.LittleEndian
	case "BE":
		order = binary.BigEndian
	default:
		return "", fmt.Errorf("bad byte order")
	}
	data, e := hex.DecodeString(strings.TrimSpace(s))
	if e != nil {
		return "", e
	}
	var rows []string
	for len(data) > 0 {
		if len(data) < 12 {
			return "", io.ErrUnexpectedEOF
		}
		n, d := uint64(order.Uint32(data)), uint64(order.Uint32(data[4:]))
		typ := order.Uint32(data[8:])
		data = data[12:]
		np, dp := n, (d+3)&^3
		if np+dp > uint64(len(data)) {
			return "", io.ErrUnexpectedEOF
		}
		name := data[:n]
		if len(name) > 0 {
			if name[len(name)-1] != 0 {
				return "", fmt.Errorf("missing name terminator")
			}
			name = name[:len(name)-1]
		}
		rows = append(rows, fmt.Sprintf("%s/%d=%x", name, typ, data[np:np+d]))
		data = data[np+dp:]
	}
	return strings.Join(rows, "\n"), nil

}
