package toolargannotations

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
)

func ToolArgAnnotations(raw string) (string, error) {

	set := token.NewFileSet()
	f, e := parser.ParseFile(set, "input.go", raw, parser.ParseComments)
	if e != nil {
		return "", e
	}
	var lines []string
	for _, group := range f.Comments {
		for _, c := range group.List {
			pos := set.PositionFor(c.Slash, false)
			if pos.Column > 2 {
				continue
			}
			rest, ok := strings.CutPrefix(c.Text, "//go:generate")
			if !ok || len(rest) == 0 || rest[0] != ' ' && rest[0] != '\t' {
				continue
			}
			lines = append(lines, fmt.Sprintf("%d:%s", pos.Line, strings.TrimSpace(rest)))
		}
	}
	return strings.Join(lines, "\n"), nil

}
