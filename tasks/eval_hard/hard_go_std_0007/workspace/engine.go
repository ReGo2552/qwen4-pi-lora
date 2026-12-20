package main

import (
	"errors"
	"fmt"
	"time"
)

func Solve(in Input) (Output, error) {
	zone, e := time.LoadLocation(in.Zone)
	if e != nil {
		return Output{}, e
	}
	if in.Zone == "" || in.Zone == "Local" {
		return Output{}, errors.New("explicit zone required")
	}
	if e = schedules(in); e != nil {
		return Output{}, e
	}
	a, e := moment(in.Start)
	if e != nil {
		return Output{}, e
	}
	b, e := moment(in.Until)
	if e != nil {
		return Output{}, e
	}
	if a.After(b) || b.Sub(a) > 31*24*time.Hour || in.Minutes < 0 {
		return Output{}, errors.New("invalid planning horizon")
	}
	t := a.UTC()
	day := ""
	used := 0
	counts := []string{}
	flush := func() {
		if used > 0 {
			counts = append(counts, fmt.Sprintf("%s:%d", day, used))
			used = 0
		}
	}
	for needed := in.Minutes; needed > 0; {
		if !t.Before(b) {
			return Output{}, errors.New("not enough open minutes")
		}
		local := t.In(zone)
		if isOpen(in, local) {
			key := local.Format("2006-01-02")
			if key != day {
				flush()
				day = key
			}
			used++
			needed--
		}
		next := t.Add(time.Minute)
		if next.In(zone).Format("2006-01-02 15:04") < local.Format("2006-01-02 15:04") {
			next = next.Add(time.Hour)
		}
		t = next
	}
	flush()
	return Output{t.Format(time.RFC3339), counts}, nil
}
