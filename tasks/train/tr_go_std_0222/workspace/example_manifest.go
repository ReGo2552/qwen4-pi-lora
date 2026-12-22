package examplemanifest

import (
	"go/doc"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// ExampleManifest is the entry point used by the local smoke tests.
func ExampleManifest(raw string) (string, error) {

	f, e := parser.ParseFile(token.NewFileSet(), "sample_test.go", raw, parser.ParseComments)
	if e != nil {
		return "", e
	}
	items := doc.Examples(f)
	sort.SliceStable(items, func(i, j int) bool { return items[i].Order < items[j].Order })
	var out []string
	for _, it := range items {
		if it.Output == "" {
			continue
		}
		mode := "ordered"
		if it.Unordered {
			mode = "unordered"
		}
		out = append(out, "Example"+it.Name+":"+mode)
	}
	return strings.Join(out, "\n"), nil
}
