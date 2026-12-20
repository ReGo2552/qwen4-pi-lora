package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"testing/fstest"
)

type boardFiles struct {
	Files map[string]string
	At    string
	Key   string
}

func InspectChangedTiles(disk fs.FS, at, key string) (string, error) {

	left, e := fs.ReadDir(disk, at)
	if e != nil {
		return "", e
	}
	right, e := fs.ReadDir(disk, key)
	if e != nil {
		return "", e
	}
	known := map[string]bool{}
	for _, x := range right {
		known[x.Name()] = x.Type().IsRegular()
	}
	var changed []string
	for _, x := range left {
		if !x.Type().IsRegular() || !known[x.Name()] {
			continue
		}
		a, e := fs.ReadFile(disk, path.Join(at, x.Name()))
		if e != nil {
			return "", e
		}
		b, e := fs.ReadFile(disk, path.Join(key, x.Name()))
		if e != nil {
			return "", e
		}
		if len(a) != len(b) && !bytes.Equal(a, b) {
			changed = append(changed, x.Name())
		}
	}
	sort.Strings(changed)
	return strings.Join(changed, "\n"), nil
}
func ChangedTiles(input string) (string, error) {

	var test boardFiles
	if err := json.Unmarshal([]byte(input), &test); err != nil {
		return "", err
	}
	disk := fstest.MapFS{}
	for name, value := range test.Files {
		if !fs.ValidPath(name) || name == "." {
			return "", fmt.Errorf("invalid file name %q", name)
		}
		disk[name] = &fstest.MapFile{Data: []byte(value)}
	}
	return InspectChangedTiles(disk, test.At, test.Key)
}
