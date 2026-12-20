package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"testing/fstest"
)

type boardFiles struct {
	Files map[string]string
	At    string
	Key   string
}

func InspectFirstCaption(disk fs.FS, at, key string) (string, error) {

	b, e := fs.ReadFile(disk, at)
	if e != nil {
		return "", e
	}
	var names []string
	if e = json.Unmarshal(b, &names); e != nil {
		return "", e
	}
	parts := make([]string, 0, len(names))
	for _, name := range names {
		if !fs.ValidPath(name) || name == "." {
			return "", fmt.Errorf("invalid caption file")
		}
		p, e := fs.ReadFile(disk, path.Join(key, name))
		if e != nil {
			return "", e
		}
		s := strings.ReplaceAll(string(p), "\ufeff", "")
		head, _, newline := strings.Cut(s, "\n")
		if newline {
			head = strings.TrimSuffix(head, "\r")
		}
		parts = append(parts, head)
	}
	return strings.Join(parts, "|"), nil
}
func FirstCaption(input string) (string, error) {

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
	return InspectFirstCaption(disk, test.At, test.Key)
}
