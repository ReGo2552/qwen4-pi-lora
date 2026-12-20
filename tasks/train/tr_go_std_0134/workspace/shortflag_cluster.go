package shortflagcluster

import (
	"fmt"
	"strings"
)

type Options struct {
	Verbose            int
	Quiet              bool
	Includes, Operands []string
}

func ParseArgs(args []string) (Options, error) {
	var o Options
	literal := false
	for p := 0; p < len(args); p++ {
		word := args[p]
		if literal || word == "-" || !strings.HasPrefix(word, "-") {
			o.Operands = append(o.Operands, word)
			continue
		}
		if word == "--" {
			literal = true
			continue
		}
		for j := 1; j < len(word); j++ {
			switch word[j] {
			case 'v':
				o.Verbose++
			case 'q':
				o.Quiet = true
			case 'I':
				value := word[j+1:]
				if value == "" {
					p++
					if p == len(args) {
						return Options{}, fmt.Errorf("missing include")
					}
					value = args[p]
				}
				o.Includes = append(o.Includes, value)
				j++
			default:
				return Options{}, fmt.Errorf("unknown option %c", word[j])
			}
		}
	}
	return o, nil
}
