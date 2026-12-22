package wirepulse

import (
	"context"
	"reflect"
	"slices"
	"testing"
)

func TestProbePacketsAreIndependent(t *testing.T) {
	in := make(chan []string, 4)
	for _, v := range [][]string{{}, {"A", "A", "B"}, {"A", "C"}, {}} {
		in <- v
	}
	close(in)
	out := make(chan Probe, 8)
	r := Raster{1, 3, []int{2, 1, 0}, []int{0, 0, 0}}
	if err := ScopeTicks(context.Background(), r, 3, in, out); err != nil {
		t.Fatal(err)
	}
	close(out)
	var labels []string
	var ticks []int
	var frames []Raster
	for z := range out {
		labels = append(labels, z.Label)
		ticks = append(ticks, z.Tick)
		frames = append(frames, z.Frame)
	}
	if !reflect.DeepEqual(labels, []string{"A", "B", "A", "C"}) || !slices.Equal(ticks, []int{1, 1, 2, 2}) {
		t.Fatalf("probes=%v ticks=%v", labels, ticks)
	}
	frames[0].Pixels[0] = 90
	if frames[1].Pixels[0] == 90 {
		t.Fatal("two probe consumers share one writeable plane")
	}
}
