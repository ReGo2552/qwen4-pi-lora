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

func InspectContentsPage(disk fs.FS, at, key string) (string, error) {

	sheet, e := fs.ReadFile(disk, at)
	if e != nil {
		return "", e
	}
	var pages []string
	for _, line := range strings.Split(string(sheet), "\n") {
		rel := strings.TrimSpace(line)
		if rel == "" {
			continue
		}
		if !fs.ValidPath(rel) || rel == "." {
			return "", fmt.Errorf("bad chapter %q", rel)
		}
		data, e := fs.ReadFile(disk, path.Join(".", rel))
		if e != nil {
			return "", e
		}
		pages = append(pages, string(data))
	}
	return strings.Join(pages, "\n"), nil
}
func ContentsPage(input string) (string, error) {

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
	return InspectContentsPage(disk, test.At, test.Key)
}
