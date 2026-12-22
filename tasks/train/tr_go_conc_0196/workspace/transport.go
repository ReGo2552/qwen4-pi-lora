package rubslide

import "sort"

type Span struct{ Writer, First, Last int }

func (r *Replica) Delta(peer []Span, limit int) []Event {
	if limit <= 0 {
		return nil
	}
	all := r.Events()
	sort.Slice(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.Writer != b.Writer {
			return a.Writer < b.Writer
		}
		return a.No < b.No
	})
	var out []Event
	for _, e := range all {
		known := false
		for _, p := range peer {
			if p.Writer == e.Writer && e.No <= p.Last {
				known = true
				break
			}
		}
		if !known {
			out = append(out, e)
			if len(out) == limit {
				break
			}
		}
	}
	return out
}
