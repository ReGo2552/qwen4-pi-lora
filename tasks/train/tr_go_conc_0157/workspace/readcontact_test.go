package clothpleat

import (
	"context"
	"errors"
	"testing"
)

func TestReadingPanelOrdersErrorsWithoutSharingPencils(t *testing.T) {
	e0, e2 := errors.New("panel member zero"), errors.New("panel member two")
	changed, release := make(chan struct{}), make(chan struct{})
	panel := []Reader{func(_ context.Context, f Raster) error { f.Pixels[0] = 123; close(changed); <-release; return e0 }, nil, func(_ context.Context, f Raster) error {
		<-changed
		defer close(release)
		if f.Pixels[0] == 123 {
			t.Error("one reviewer's pencil marked another copy")
		}
		return e2
	}}
	if e := ReadContact(context.Background(), patterned(2, 2), panel); e != e0 {
		t.Fatalf("error chosen by completion rather than panel order: %v", e)
	}
}
