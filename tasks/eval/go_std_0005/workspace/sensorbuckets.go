package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

func readZone(s *bufio.Scanner) (*time.Location, error) {
	if !s.Scan() {
		return nil, fmt.Errorf("missing offset")
	}
	n, e := strconv.Atoi(strings.TrimSpace(s.Text()))
	if e != nil || n < -840 || n > 840 {
		return nil, fmt.Errorf("bad offset")
	}
	return time.FixedZone("report", n), nil
}
func BucketReadings(in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	loc, e := readZone(sc)
	if e != nil {
		return e
	}
	totals := map[string]int64{}
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 {
			return fmt.Errorf("expected time and reading")
		}
		t, e := time.Parse(time.RFC3339, f[0])
		if e != nil {
			return e
		}
		v, e := strconv.ParseInt(f[1], 10, 64)
		if e != nil {
			return e
		}
		key := t.In(loc).Format("2006-01-02")
		totals[key] += v
	}
	if e := sc.Err(); e != nil {
		return e
	}
	var dates []string
	for d := range totals {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	for _, d := range dates {
		if _, e := fmt.Fprintf(out, "%s %d\n", d, totals[d]); e != nil {
			return e
		}
	}
	return nil
}
