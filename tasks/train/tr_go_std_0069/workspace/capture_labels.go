package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
)

func wireCaptureLabel(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertCaptureLabel(src io.Reader, dst io.Writer) error {

	var rule struct{ Pattern, Template, Text string }
	if e := json.NewDecoder(src).Decode(&rule); e != nil {
		return e
	}
	rx, e := regexp.Compile(rule.Pattern)
	if e != nil {
		return e
	}
	m := rx.FindStringIndex(rule.Text)
	if m == nil {
		return fmt.Errorf("no label match")
	}
	result := rx.ExpandString(nil, rule.Template, rule.Text, m)
	_, e = dst.Write(result)
	return e
}
func CaptureLabel(input string) (string, error) {

	raw, err := wireCaptureLabel(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertCaptureLabel(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
