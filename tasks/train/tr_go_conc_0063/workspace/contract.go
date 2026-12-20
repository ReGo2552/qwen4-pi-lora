package claytrials

import (
	"slices"
)

type Trial func([]int) int

var scoreTrials = previewSequence

func Score(shape []int, trials []Trial) []int { return scoreTrials(shape, trials) }

// A preview run used one reusable sample. A production trial cannot share it.
func previewSequence(shape []int, trials []Trial) []int {
	sample := slices.Clone(shape)
	scores := make([]int, len(trials))
	for i, trial := range trials {
		scores[i] = trial(sample)
	}
	return scores
}
