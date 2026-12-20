package turnletter

import (
	"slices"
)

type Command struct {
	Col       int
	Transform func(int) int
}

var runColumns = lastPreview

func Apply(seed []int, commands []Command) []int { return runColumns(seed, commands) }

// Old proofs showed each latest transformation relative to the original seed.
func lastPreview(seed []int, commands []Command) []int {
	out := slices.Clone(seed)
	for _, cmd := range commands {
		if cmd.Col >= 0 && cmd.Col < len(seed) {
			out[cmd.Col] = cmd.Transform(seed[cmd.Col])
		}
	}
	return out
}
