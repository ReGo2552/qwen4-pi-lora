package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"
)

func wireWeekLabels(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertWeekLabels(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	var a []string
	for _, s := range strings.Split(string(b), "\n") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		day, e := time.Parse("2006-01-02", s)
		if e != nil {
			return e
		}
		_, week := day.ISOWeek()
		year := day.Year()
		a = append(a, fmt.Sprintf("%04d-W%02d", year, week))
	}
	_, e = io.WriteString(dst, strings.Join(a, "\n"))
	return e
}
func WeekLabels(input string) (string, error) {

	raw, err := wireWeekLabels(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertWeekLabels(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
