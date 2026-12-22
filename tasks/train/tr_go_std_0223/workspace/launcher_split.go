package launchersplit

import (
	"encoding/json"
	"fmt"
	"strings"
)

// LauncherSplit is the entry point used by the local smoke tests.
func LauncherSplit(raw string) (string, error) {

	s, _, _ := strings.Cut(raw, "\n")
	s, ok := strings.CutPrefix(s, "#!")
	if !ok {
		return "", fmt.Errorf("missing shebang")
	}
	s = strings.TrimSpace(s)
	j := strings.IndexAny(s, " \t")
	name, rest := s, ""
	if j >= 0 {
		name, rest = s[:j], strings.TrimSpace(s[j:])
	}
	if !strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("absolute interpreter required")
	}
	args := []string{name}
	if name == "/usr/bin/env" {
		k := strings.IndexAny(rest, " \t")
		if k < 0 || rest[:k] != "-S" {
			return "", fmt.Errorf("env -S required")
		}
		args = nil
		var w strings.Builder
		var quote rune
		escape, word := false, false
		for _, r := range rest[k+1:] {
			switch {
			case escape:
				w.WriteRune(r)
				escape = false
				word = true
			case r == '\\' && quote != '\'':
				escape = true
				word = true
			case quote != 0:
				if r == quote {
					quote = 0
				} else {
					w.WriteRune(r)
				}
			case r == '"' || r == '\'':
				quote = r
				word = w.Len() > 0
			case r == ' ' || r == '\t':
				if word {
					args = append(args, w.String())
					w.Reset()
					word = false
				}
			default:
				w.WriteRune(r)
				word = true
			}
		}
		if quote != 0 || escape {
			return "", fmt.Errorf("truncated quoted word")
		}
		if word {
			args = append(args, w.String())
		}
		if len(args) == 0 || args[0] == "" {
			return "", fmt.Errorf("empty command")
		}
	} else if rest != "" {
		args = append(args, rest)
	}
	b, e := json.Marshal(args)
	return string(b), e
}
