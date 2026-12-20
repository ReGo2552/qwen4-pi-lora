package main

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

func (x *expander) expand(args []string, dir string) error {
	for _, a := range args {
		switch {
		case x.literal:
			x.out = append(x.out, strings.TrimPrefix(a, "@"))
		case a == "--":
			x.literal = true
			x.out = append(x.out, a)
		case strings.HasPrefix(a, "@@"):
			x.out = append(x.out, a[1:])
		case strings.HasPrefix(a, "@"):
			name := path.Join(dir, a[1:])
			data, ok := x.files[name]
			if !ok || x.active[name] {
				return fmt.Errorf("unavailable source %s", name)
			}
			tokens, e := lex(data)
			if e != nil {
				return e
			}
			x.active[name] = true
			for _, token := range tokens {
				x.out = append(x.out, token)
			}
		default:
			x.out = append(x.out, a)
		}
	}
	return nil
}
func Solve(in Input) (Output, error) {
	x := expander{files: in.Files, active: map[string]bool{}}
	if e := x.expand(in.Args, "."); e != nil {
		return Output{}, e
	}
	o := Output{Tags: []string{}, Items: []string{}}
	literal := false
	for i := 0; i < len(x.out); i++ {
		v := x.out[i]
		if literal {
			o.Items = append(o.Items, v)
			continue
		}
		if v == "--" {
			literal = true
			continue
		}
		if v == "--clear-tags" {
			o.Tags = []string{}
			continue
		}
		if !strings.HasPrefix(v, "--") {
			o.Items = append(o.Items, v)
			continue
		}
		k, arg, inline := strings.Cut(v, "=")
		if k != "--label" && k != "--tag" {
			return Output{}, errors.New("unknown option")
		}
		if !inline {
			i++
			if i == len(x.out) || x.out[i] == "--" {
				return Output{}, errors.New("missing option value")
			}
			arg = x.out[i]
		}
		if k == "--label" {
			o.Label = arg
		} else {
			o.Tags = append(o.Tags, arg)
		}
	}
	return o, nil
}
