package audiopairs

import (
	"context"
	"slices"
	"testing"
	"time"
)

func microphone(samples []int) <-chan int {
	output := make(chan int, len(samples))
	for _, a := range samples {
		output <- a
	}
	close(output)
	return output
}
func TestFieldRecorder(t *testing.T) {
	cases := []struct {
		name     string
		l, r     []int
		expected []Pair
	}{
		{"silence", nil, nil, nil},
		{"offsets", []int{-1, 0, 1}, []int{12, 13, 14}, []Pair{{-1, 12}, {0, 13}, {1, 14}}},
		{"one left", []int{20}, []int{8, 9}, []Pair{{20, 8}}},
		{"right empty", []int{0, 5}, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, r := microphone(c.l), microphone(c.r)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			var frames []Pair
			for pair := range Zip(ctx, l, r) {
				frames = append(frames, pair)
			}
			if !slices.Equal(frames, c.expected) {
				t.Fatalf("recorded %v want %v", frames, c.expected)
			}
		})
	}
}
