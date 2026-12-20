package rectosign

import (
	"testing"
	"time"
)

func TestAlignedSignatureStillReleasesBothCutters(t *testing.T) {
	tk := NewTicket()
	a, b := tk.Wait(), tk.Wait()
	tk.Seal(0)
	tk.Seal(11)
	select {
	case <-a:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("no trim blocked the first cutter")
	}
	select {
	case <-b:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("second cutter blocked")
	}
	if n, ready := tk.Result(); !ready || n != 0 {
		t.Fatal("zero padding overwritten")
	}
}
