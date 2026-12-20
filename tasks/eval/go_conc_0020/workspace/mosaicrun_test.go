package mosaicrun

import (
	"context"
	"reflect"
	"sync"
	"testing"
)

func TestEveryTile(t *testing.T) {
	var mu sync.Mutex
	hits := map[int]int{}
	err := Check(context.Background(), []int{2, 5, 8, 2}, 2, func(_ context.Context, id int) error { mu.Lock(); defer mu.Unlock(); hits[id]++; return nil })
	if err != nil || !reflect.DeepEqual(hits, map[int]int{2: 2, 5: 1, 8: 1}) {
		t.Fatal(err, hits)
	}
}
