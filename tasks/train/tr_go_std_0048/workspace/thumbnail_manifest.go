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

func InspectThumbPointer(disk fs.FS, at, key string) (string, error) {

	b, e := fs.ReadFile(disk, at)
	if e != nil {
		return "", e
	}
	name := strings.TrimSpace(string(b))
	if strings.HasSuffix(name, "\n") {
		name = strings.TrimSuffix(name, "\n")
		name = strings.TrimSuffix(name, "\r")
	}
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "/\r\n") {
		return "", fmt.Errorf("invalid thumbnail")
	}
	v, e := fs.ReadFile(disk, path.Join(path.Dir(at), name))
	return string(v), e
}
func ThumbPointer(input string) (string, error) {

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
	return InspectThumbPointer(disk, test.At, test.Key)
}
