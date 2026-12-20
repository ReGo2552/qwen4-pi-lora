package main

import (
	"errors"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

type Input struct {
	Zone, Start, Until string
	Minutes            int
	Weekly, Overrides  map[string][]Window
}
type Window struct{ From, To int }
type Output struct {
	End  string
	Days []string
}

func moment(s string) (time.Time, error) {
	t, e := time.Parse(time.RFC3339, s)
	if e != nil {
		return time.Time{}, e
	}
	if t.Second() != 0 || t.Nanosecond() != 0 {
		return time.Time{}, errors.New("minute precision required")
	}
	return t, nil
}
func schedules(in Input) error {
	for k, spans := range in.Weekly {
		if len(k) != 1 || !strings.Contains("0123456", k) {
			return errors.New("weekday")
		}
		if err := validWindows(spans); err != nil {
			return err
		}
	}
	for k, spans := range in.Overrides {
		if _, e := time.Parse("2006-01-02", k); e != nil {
			return e
		}
		if err := validWindows(spans); err != nil {
			return err
		}
	}
	return nil
}
func validWindows(spans []Window) error {
	for _, w := range spans {
		if w.From < 0 || w.From > 1439 || w.To < 0 || w.To > 1440 || w.From == w.To {
			return errors.New("invalid interval")
		}
	}
	return nil
}
func dayWindows(in Input, day time.Time) []Window {
	key := day.Format("2006-01-02")
	if w, ok := in.Overrides[key]; ok && len(w) > 0 {
		return w
	}
	return in.Weekly[strconv.Itoa(int(day.Weekday()))]
}
