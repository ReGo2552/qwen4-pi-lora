package attributepaths

import (
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
)

// AttributePaths is the entry point used by the local smoke tests.
func AttributePaths(raw string) (string, error) {

	type wire struct {
		Key, Text string
		Children  []json.RawMessage
	}
	var decode func(json.RawMessage) (slog.Attr, error)
	decode = func(b json.RawMessage) (slog.Attr, error) {
		var w wire
		if e := json.Unmarshal(b, &w); e != nil {
			return slog.Attr{}, e
		}
		if w.Children == nil {
			return slog.String(w.Key, w.Text), nil
		}
		var children []slog.Attr
		for _, p := range w.Children {
			v, e := decode(p)
			if e != nil {
				return slog.Attr{}, e
			}
			children = append(children, v)
		}
		return slog.Attr{Key: w.Key, Value: slog.GroupValue(children...)}, nil
	}
	var src []json.RawMessage
	if e := json.Unmarshal([]byte(raw), &src); e != nil {
		return "", e
	}
	var rows []string
	var walk func([]string, slog.Attr)
	walk = func(path []string, a slog.Attr) {
		if a.Value.Kind() == slog.KindGroup {
			next := path
			if a.Value.Kind() == slog.KindGroup {
				next = append(slices.Clone(path), a.Key)
			}
			for _, c := range a.Value.Group() {
				walk(next, c)
			}
			return
		}
		parts := append(slices.Clone(path), a.Key)
		rows = append(rows, strings.Join(parts, ".")+"="+a.Value.String())
	}
	for _, b := range src {
		v, e := decode(b)
		if e != nil {
			return "", e
		}
		walk(nil, v)
	}
	return strings.Join(rows, "\n"), nil
}
