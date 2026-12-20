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

func InspectClipTranscript(disk fs.FS, at, key string) (string, error) {

	if !fs.ValidPath(at) || at == "." {
		return "", fmt.Errorf("invalid recording")
	}
	ext := path.Ext(at)
	target := strings.TrimSuffix(strings.SplitN(at, ".", 2)[0], ext) + ".vtt"
	b, e := fs.ReadFile(disk, target)
	return string(b), e
}
func ClipTranscript(input string) (string, error) {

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
	return InspectClipTranscript(disk, test.At, test.Key)
}
