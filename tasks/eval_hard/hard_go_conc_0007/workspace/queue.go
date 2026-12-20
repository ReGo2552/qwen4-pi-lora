package cuejoin

import "sort"

type Cue struct {
	Tick      int
	Text      string
	Watermark bool
}
type Item struct {
	Tick, Source int
	Text         string
}
type tray struct {
	pending []Item
	floor   []int
	closed  []bool
}

func (t *tray) take() (Item, bool) {
	if len(t.pending) == 0 {
		return Item{}, false
	}
	sort.SliceStable(t.pending, func(i, j int) bool {
		a, b := t.pending[i], t.pending[j]
		if a.Tick != b.Tick {
			return a.Tick < b.Tick
		}
		return a.Source > b.Source
	})
	first := t.pending[0]
	for i, v := range t.floor {
		if !t.closed[i] && first.Tick >= v {
			return Item{}, false
		}
	}
	t.pending[0] = Item{}
	t.pending = t.pending[1:]
	return first, true
}
