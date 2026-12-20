package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func wireRuleSegments(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertRuleSegments(src io.Reader, dst io.Writer) error {

	var head [5]byte
	if _, e := io.ReadFull(src, head[:]); e != nil {
		return e
	}
	if string(head[:4]) != "RULE" {
		return fmt.Errorf("invalid signature")
	}
	last := 0
	var out []string
	for i := 0; i < int(head[4]); i++ {
		var pair [2]byte
		if _, e := io.ReadFull(src, pair[:]); e != nil {
			return e
		}
		end := int(binary.BigEndian.Uint16(pair[:]))
		if end <= last {
			return fmt.Errorf("nonascending end")
		}
		out = append(out, strconv.Itoa(end))
		last = end
	}
	var probe [1]byte
	_, e := io.ReadFull(src, probe[:])
	if e != io.EOF {
		return fmt.Errorf("trailing or unreadable data")
	}
	_, e = io.WriteString(dst, strings.Join(out, ","))
	return e
}
func RuleSegments(input string) (string, error) {

	raw, err := wireRuleSegments(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertRuleSegments(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
