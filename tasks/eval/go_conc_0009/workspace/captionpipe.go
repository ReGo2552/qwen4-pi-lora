package captionpipe

import (
	"context"
	"strings"
)

func Normalize(s string) (string, bool) { s = strings.TrimSpace(s); return s, s != "" }
func Pump(ctx context.Context, src <-chan string, dst chan<- string) (int, error) {
	n := 0
	for {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		select {
		case <-ctx.Done():
			return n, ctx.Err()
		case line, ok := <-src:
			if !ok {
				return n, nil
			}
			v, keep := Normalize(line)
			if !keep {
				continue
			}
			dst <- v
			n++
		}
	}
}
