package zoneboundend

import (
	"fmt"
	"strings"
	"time"
)

// ZoneBoundEnd is the entry point used by the local smoke tests.
func ZoneBoundEnd(raw string) (string, error) {

	name, s, ok := strings.Cut(raw, "|")
	if !ok || name == "" || name == "Local" {
		return "", fmt.Errorf("named zone and instant required")
	}
	loc, e := time.LoadLocation(name)
	if e != nil {
		return "", e
	}
	t, e := time.Parse(time.RFC3339, s)
	if e != nil {
		return "", e
	}
	v := t.In(loc)
	_, off := v.Zone()
	_, end := v.ZoneBounds()
	if end.IsZero() {
		return fmt.Sprintf("%d|open", off), nil
	}
	_, next := end.Add(-time.Nanosecond).In(loc).Zone()
	return fmt.Sprintf("%d|%s|%d", off, end.UTC().Format(time.RFC3339), next), nil
}
