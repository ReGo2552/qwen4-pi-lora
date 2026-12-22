package collarstyles

import (
	"errors"
	"sort"
)

type ID struct{ Writer, No int }
type Event struct{ Writer, No, Beat, Lane, Kind, Value int }
type Summary [4]int

func (e Event) Key() ID { return ID{e.Writer, e.No} }
func (e Event) Valid() bool {
	return e.Writer >= 0 && e.Writer < 8 && e.No > 0 && e.Beat >= 0 && e.Beat < 1000 && e.Lane >= 0 && e.Lane < 4 && e.Kind >= 0 && e.Kind < 4 && e.Value >= 0 && e.Value < 16
}

var ErrEvent = errors.New("invalid annotation event")
var ErrCollision = errors.New("incompatible event payload for identity")

func chronological(rows []Event) {
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Beat != b.Beat {
			return a.Beat < b.Beat
		}
		if a.Writer != b.Writer {
			return a.Writer < b.Writer
		}
		return a.No < b.No
	})
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
