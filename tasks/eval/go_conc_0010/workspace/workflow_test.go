package firsttile

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
)

type tileStore struct {
	data  map[string]string
	reads atomic.Int32
}

func (s *tileStore) reader(key string) Reader {
	return func(ctx context.Context) (string, error) {
		s.reads.Add(1)
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if tile, ok := s.data[key]; ok {
			return tile, nil
		}
		return "", fmt.Errorf("missing tile %s", key)
	}
}
func TestLocalArchive(t *testing.T) {
	store := tileStore{data: map[string]string{"gallery": "thumbnail", "empty": ""}}
	cases := []struct {
		key, val string
		wantErr  error
	}{
		{"gallery", "thumbnail", nil}, {"empty", "", nil}, {"docks", "", ErrUnavailable},
	}
	for _, c := range cases {
		v, e := Fetch(context.Background(), []Reader{store.reader(c.key)})
		if !errors.Is(e, c.wantErr) || v != c.val {
			t.Errorf("%q: %q, %v", c.key, v, e)
		}
	}
	if store.reads.Load() != 3 {
		t.Fatal("unexpected lookups", store.reads.Load())
	}
}
func TestArchiveNotReadAfterShutdown(t *testing.T) {
	store := tileStore{data: map[string]string{"x": "image"}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, e := Fetch(ctx, []Reader{store.reader("x")})
	if !errors.Is(e, context.Canceled) || store.reads.Load() != 0 {
		t.Fatal(e, store.reads.Load())
	}
}
