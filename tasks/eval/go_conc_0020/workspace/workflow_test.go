package mosaicrun

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestInventoryLabels(t *testing.T) {
	labels := map[int]string{10: "ochre", 11: "linen", 12: "sky"}
	for _, workers := range []int{-1, 1, 7} {
		var mu sync.Mutex
		received := map[string]int{}
		err := Check(context.Background(), []int{12, 10, 10, 11}, workers, func(_ context.Context, id int) error {
			label, ok := labels[id]
			if !ok {
				return fmt.Errorf("unknown tile %d", id)
			}
			mu.Lock()
			defer mu.Unlock()
			received[label]++
			return nil
		})
		if err != nil || !reflect.DeepEqual(received, map[string]int{"sky": 1, "linen": 1, "ochre": 2}) {
			t.Errorf("%d workers: %v %v", workers, received, err)
		}
	}
}
func TestUnusedEmptyBatch(t *testing.T) {
	if err := Check(context.Background(), nil, 5, func(context.Context, int) error { t.Fatal("checked a nonexistent tile"); return nil }); err != nil {
		t.Fatal(err)
	}
}
