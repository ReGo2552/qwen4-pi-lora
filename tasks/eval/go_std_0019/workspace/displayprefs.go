package main

import (
	"encoding/json"
	"fmt"
	"io"
)

func mergePrefs(original, change any) any {
	patch, ok := change.(map[string]any)
	if !ok {
		return change
	}
	target, ok := original.(map[string]any)
	if !ok {
		target = map[string]any{}
	}
	for key, val := range patch {
		if val == nil {
			delete(target, key)
			continue
		}
		target[key] = val
	}
	return target
}
func PatchPreferences(in io.Reader, out io.Writer) error {
	d := json.NewDecoder(in)
	d.UseNumber()
	var original, change, extra any
	if e := d.Decode(&original); e != nil {
		return e
	}
	if e := d.Decode(&change); e != nil {
		return e
	}
	if e := d.Decode(&extra); e != io.EOF {
		return fmt.Errorf("expected exactly two values")
	}
	return json.NewEncoder(out).Encode(mergePrefs(original, change))
}
