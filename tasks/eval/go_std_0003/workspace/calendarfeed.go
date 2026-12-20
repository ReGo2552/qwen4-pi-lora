package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func unfolded(in io.Reader, visit func(string) error) error {
	sc := bufio.NewScanner(in)
	var pending string
	has := false
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if !has {
				return fmt.Errorf("orphan continuation")
			}
			pending += " " + strings.TrimSpace(line)
			continue
		}
		if has {
			if e := visit(pending); e != nil {
				return e
			}
		}
		pending = line
		has = true
	}
	if e := sc.Err(); e != nil {
		return e
	}
	if has {
		return visit(pending)
	}
	return nil
}
func ExportTitles(in io.Reader, out io.Writer) error {
	inside, have := false, false
	title := ""
	return unfolded(in, func(s string) error {
		switch {
		case s == "BEGIN:VEVENT":
			inside = true
			have = false
			title = ""
		case s == "END:VEVENT":
			if inside && have {
				if _, e := fmt.Fprintln(out, title); e != nil {
					return e
				}
			}
			inside = false
			have = false
		case inside && strings.HasPrefix(s, "SUMMARY:"):
			title = strings.TrimPrefix(s, "SUMMARY:")
			have = true
		}
		return nil
	})
}
