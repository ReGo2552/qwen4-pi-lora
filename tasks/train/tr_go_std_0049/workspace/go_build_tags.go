package main

import (
	"encoding/json"
	"fmt"
	"go/build/constraint"
	"io/fs"
	"strings"
	"testing/fstest"
)

type boardFiles struct {
	Files map[string]string
	At    string
	Key   string
}

func InspectMirrorBuild(disk fs.FS, at, key string) (string, error) {

	source, e := fs.ReadFile(disk, at)
	if e != nil {
		return "", e
	}
	enabled := map[string]bool{}
	for _, s := range strings.Split(key, ",") {
		enabled[strings.TrimSpace(s)] = true
	}
	var expr constraint.Expr
	for _, line := range strings.Split(string(source), "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "package ") {
			break
		}
		if !constraint.IsGoBuild(s) {
			continue
		}
		if expr != nil {
			return "", fmt.Errorf("duplicate build expression")
		}
		expr, e = constraint.Parse(s)
		if e != nil {
			return "", e
		}
	}
	if expr != nil && !expr.Eval(func(tag string) bool { return !enabled[tag] }) {
		return "skipped", nil
	}
	return "included", nil
}
func MirrorBuild(input string) (string, error) {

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
	return InspectMirrorBuild(disk, test.At, test.Key)
}
