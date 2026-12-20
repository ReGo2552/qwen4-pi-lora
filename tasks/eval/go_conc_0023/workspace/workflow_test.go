package closingqueue

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestRestorerMorningShift(t *testing.T) {
	q := New()
	categories := []string{"gilding", "paper", "glue", "paint"}
	for _, c := range categories {
		if !q.Push(c) {
			t.Fatal(c)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for j, want := range categories {
		got, err := q.Pop(ctx)
		if err != nil || got != want {
			t.Fatalf("restorer %d got %q %v", j, got, err)
		}
		if q.Len() != len(categories)-j-1 {
			t.Fatal(q.Len())
		}
	}
	q.Close()
	if _, e := q.Pop(ctx); !errors.Is(e, io.EOF) {
		t.Fatal(e)
	}
}
