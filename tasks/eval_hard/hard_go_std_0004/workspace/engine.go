package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
)

func Solve(in Input) (Output, error) {
	if in.PPQ < 1 || in.PPQ > 32767 {
		return nil, errors.New("bad PPQ")
	}
	events := []event{}
	for i, s := range in.Tracks {
		b, e := hex.DecodeString(s)
		if e != nil {
			return nil, e
		}
		items, e := parseTrack(b, i)
		if e != nil {
			return nil, e
		}
		events = append(events, items...)
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].track != events[j].track {
			return events[i].track < events[j].track
		}
		return events[i].tick < events[j].tick
	})
	tempo := int64(500000)
	last := int64(0)
	numer := int64(0)
	out := []string{}
	for _, ev := range events {
		numer += ((ev.tick - last) * tempo / int64(in.PPQ)) * int64(in.PPQ)
		last = ev.tick
		if ev.emit {
			out = append(out, fmt.Sprintf("%d:%d:%d:%d", numer/int64(in.PPQ), ev.track, ev.channel, ev.note))
		}
		if ev.tempo > 0 {
			tempo = ev.tempo
		}
	}
	return out, nil
}
