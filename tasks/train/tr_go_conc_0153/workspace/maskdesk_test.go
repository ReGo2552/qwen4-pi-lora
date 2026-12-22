package maskrebuild

import (
	"context"
	"slices"
	"sync"
	"testing"
)

func TestGuideVersionNamesActualReconstruction(t *testing.T) {
	d := &MaskDesk{}
	one := []int{3, 3, 3, 3}
	stamp := d.Replace(one)
	one[1] = 0
	entered, release := make(chan struct{}), make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	var pic Raster
	var version uint64
	var err error
	go func() {
		defer close(done)
		pic, version, err = d.Reconstruct(context.Background(), Raster{2, 2, []int{5, 3, 3, 5}, nil}, 1, 2, func(context.Context, int, int, int) error { once.Do(func() { close(entered) }); <-release; return nil })
	}()
	<-entered
	d.Replace([]int{0, 0, 0, 0})
	close(release)
	<-done
	if version != stamp || err != nil || !slices.Equal(pic.Pixels, []int{3, 3, 3, 3}) {
		t.Fatalf("frame was not labelled with its guide: v=%d %v %v", version, pic, err)
	}
}
