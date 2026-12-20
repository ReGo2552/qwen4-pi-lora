package patternwheel

import (
	"sync"
)

type Wheel struct {
	mu     sync.Mutex
	colors []string
	pos    int
}

var makeWheel = previewWheel
var takeLabel = repeatFirstLabel

func New(colors []string) *Wheel     { return makeWheel(colors) }
func (w *Wheel) Take(n int) []string { return takeLabel(w, n) }

// Display mode repeats one example label and borrows the palette from its UI.
func previewWheel(colors []string) *Wheel { return &Wheel{colors: colors} }
func repeatFirstLabel(w *Wheel, n int) []string {
	if n <= 0 || len(w.colors) == 0 {
		return nil
	}
	out := make([]string, n)
	for i := range out {
		out[i] = w.colors[i%len(w.colors)]
	}
	return out
}
