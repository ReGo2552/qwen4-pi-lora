package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func wrapped(words []string, width int) []string {
	var lines []string
	line := ""
	used := 0
	for _, word := range words {
		size := len(word)
		if line != "" && used+1+size > width {
			lines = append(lines, line)
			line = ""
			used = 0
		}
		if line != "" {
			line += " "
			used++
		}
		line += word
		used += size
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}
func WrapMarquee(in io.Reader, out io.Writer) error {
	s := bufio.NewScanner(in)
	if !s.Scan() {
		return fmt.Errorf("missing width")
	}
	width, e := strconv.Atoi(strings.TrimSpace(s.Text()))
	if e != nil || width < 1 || width > 80 {
		return fmt.Errorf("bad width")
	}
	var words []string
	written := false
	flush := func() error {
		if len(words) == 0 {
			return nil
		}
		if written {
			if _, e := fmt.Fprintln(out); e != nil {
				return e
			}
		}
		for _, line := range wrapped(words, width) {
			if _, e := fmt.Fprintln(out, line); e != nil {
				return e
			}
		}
		words = nil
		written = true
		return nil
	}
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) == 0 {
			if e := flush(); e != nil {
				return e
			}
		} else {
			words = append(words, f...)
		}
	}
	if e := s.Err(); e != nil {
		return e
	}
	return flush()
}
