package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

func monthly(start time.Time, step int) time.Time {
	first := time.Date(start.Year(), start.Month()+time.Month(step), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	day := start.Day()
	if day > last {
		day = last
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, time.UTC)
}
func WriteVisits(in io.Reader, out io.Writer) error {
	s := bufio.NewScanner(in)
	for s.Scan() {
		fields := strings.Fields(s.Text())
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			return fmt.Errorf("expected date and count")
		}
		start, e := time.Parse("2006-01-02", fields[0])
		if e != nil {
			return e
		}
		n, e := strconv.Atoi(fields[1])
		if e != nil || n < 1 || n > 120 {
			return fmt.Errorf("bad count")
		}
		for k := 0; k < n; k++ {
			visit := start
			if k > 0 {
				start = monthly(start, 1)
				visit = start
			}
			if _, e = fmt.Fprintln(out, visit.Format("2006-01-02")); e != nil {
				return e
			}
		}
	}
	return s.Err()
}
