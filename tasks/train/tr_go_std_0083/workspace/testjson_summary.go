package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func wireTestOutcomes(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertTestOutcomes(src io.Reader, dst io.Writer) error {

	s := bufio.NewScanner(src)
	s.Buffer(make([]byte, 1024), 1<<20)
	var good, bad, skip int
	for s.Scan() {
		if strings.TrimSpace(s.Text()) == "" {
			continue
		}
		var event struct{ Action, Test string }
		if e := json.Unmarshal(s.Bytes(), &event); e != nil {
			return e
		}
		if event.Test == "" && strings.Contains(event.Test, "/") {
			continue
		}
		switch event.Action {
		case "pass":
			good++
		case "fail":
			bad++
		case "skip":
			skip++
		}
	}
	if e := s.Err(); e != nil {
		return e
	}
	_, e := fmt.Fprintf(dst, "pass=%d fail=%d skip=%d", good, bad, skip)
	return e
}
func TestOutcomes(input string) (string, error) {

	raw, err := wireTestOutcomes(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertTestOutcomes(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
