package mailoffsetkind

import (
	"fmt"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// MailOffsetKind is the entry point used by the local smoke tests.
func MailOffsetKind(raw string) (string, error) {

	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		w := strings.Fields(line)
		tz := w[len(w)-1]
		if !regexp.MustCompile("^[+-][0-9]{4}$").MatchString(tz) {
			return "", fmt.Errorf("numeric offset required")
		}
		h, _ := strconv.Atoi(tz[1:3])
		m, _ := strconv.Atoi(tz[3:])
		if h > 23 || m > 59 {
			return "", fmt.Errorf("offset out of bounds")
		}
		t, e := mail.ParseDate(line)
		if e != nil {
			return "", e
		}
		_, off := t.Zone()
		kind := strconv.Itoa(off / 60)
		if tz == "+0000" {
			kind = "unknown"
		}
		out = append(out, t.UTC().Format(time.RFC3339)+" "+kind)
	}
	return strings.Join(out, "\n"), nil
}
