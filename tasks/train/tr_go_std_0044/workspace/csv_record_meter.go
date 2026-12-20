package main

import (
	"bytes"
	"encoding/csv"
	"io"
	"strconv"
	"strings"
)

func wireRecordOffsets(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertRecordOffsets(src io.Reader, dst io.Writer) error {

	r := csv.NewReader(src)
	r.FieldsPerRecord = -1
	var offsets []string
	for {
		_, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		offsets = append(offsets, strconv.FormatInt(r.InputOffset()-1, 10))
	}
	_, e := io.WriteString(dst, strings.Join(offsets, ","))
	return e
}
func RecordOffsets(input string) (string, error) {

	raw, err := wireRecordOffsets(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertRecordOffsets(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
