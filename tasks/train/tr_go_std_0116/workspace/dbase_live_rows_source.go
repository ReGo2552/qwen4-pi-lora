package dbaseliverows

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"
)

type column struct {
	name   string
	kind   byte
	off, n int
}
type table struct {
	selected []string
	columns  map[string]column
	rows     [][]byte
}

func parseDbaseLiveRows(raw string) (table, error) {

	var t table
	head, data, ok := strings.Cut(strings.TrimSpace(raw), "\n")
	if !ok {
		return t, fmt.Errorf("two lines required")
	}
	t.selected = strings.Split(head, ",")
	bin, e := base64.StdEncoding.DecodeString(data)
	if e != nil {
		return t, e
	}
	if len(bin) < 33 || bin[0] != 3 {
		return t, fmt.Errorf("invalid dbf header")
	}
	count := int(binary.LittleEndian.Uint32(bin[4:]))
	h := int(binary.LittleEndian.Uint16(bin[8:]))
	reclen := int(binary.LittleEndian.Uint16(bin[10:]))
	if h < 33 || h > len(bin) || (h-33)%32 != 0 || bin[h-1] != 13 || reclen < 1 {
		return t, fmt.Errorf("invalid layout")
	}
	t.columns = map[string]column{}
	at := 0
	for j := 32; j < h-1; j += 32 {
		f := bin[j : j+32]
		name := string(bytes.SplitN(f[:11], []byte{0}, 2)[0])
		kind := f[11]
		n := int(f[16])
		if name == "" || n == 0 || kind != 'C' && kind != 'N' {
			return t, fmt.Errorf("invalid descriptor")
		}
		if _, exists := t.columns[name]; exists {
			return t, fmt.Errorf("duplicate field")
		}
		t.columns[name] = column{name, kind, at, n}
		at += n
	}
	if at != reclen {
		return t, fmt.Errorf("record length mismatch")
	}
	bin = bin[h:]
	if count > len(bin)/reclen {
		return t, fmt.Errorf("truncated rows")
	}
	for i := 0; i < count; i++ {
		t.rows = append(t.rows, bin[:reclen])
		bin = bin[reclen:]
	}
	if len(bin) != 0 && (len(bin) != 1 || bin[0] != 26) {
		return t, fmt.Errorf("unexpected tail")
	}
	return t, nil

}
