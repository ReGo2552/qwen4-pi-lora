package tenthframe

import (
	"strings"
	"testing"
)

func TestRoomStagesBeforeApplying(t *testing.T) {
	room := NewPreviewRoom()
	change, err := room.Stage("folio", "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X")
	if err != nil || change.Issue != "" || change.HadOld || change.New != "30 60 90 120 150 180 210 240 270 300" {
		t.Fatalf("first stage: %+v, %v", change, err)
	}
	if len(room.Snapshot()) != 0 {
		t.Fatal("proposal changed the committed state")
	}
	n, err := room.Apply()
	if n != 1 || err != nil {
		t.Fatalf("apply: %d, %v", n, err)
	}
	second, err := room.Stage("folio", "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X")
	if err != nil || !second.HadOld || second.Old != change.New {
		t.Fatalf("second stage: %+v, %v", second, err)
	}
	if len(room.Preview(PreviewChanged)) != 0 || len(room.Preview(PreviewAll)) != 1 {
		t.Error("unchanged record incorrectly classified")
	}
	n, err = room.Apply()
	if n != 0 || err != nil {
		t.Fatalf("apply identical document: %d, %v", n, err)
	}
}
func TestRoomRecoveryDoesNotLoseDocuments(t *testing.T) {
	room := NewPreviewRoom()
	if _, err := room.Stage("unrelated", "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X"); err != nil {
		t.Fatal(err)
	}
	bad, err := room.Stage("broken", "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\nX 3 8")
	if err != nil || bad.Issue == "" {
		t.Fatalf("issue was not retained: %+v, %v", bad, err)
	}
	n, err := room.Apply()
	if err == nil || n != 0 || len(room.Snapshot()) != 0 {
		t.Fatalf("partial apply: n=%d err=%v saved=%v", n, err, room.Snapshot())
	}
	if len(room.Preview(PreviewAll)) != 2 {
		t.Fatal("unsuccessful apply cleared proposals")
	}
	fixed, err := room.Stage("broken", "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X")
	if err != nil || fixed.Issue != "" {
		t.Fatalf("could not repair: %+v, %v", fixed, err)
	}
	if n, err = room.Apply(); n != 2 || err != nil {
		t.Fatalf("recovery apply: %d,%v", n, err)
	}
}
func TestRoomLabelsAndWithdrawal(t *testing.T) {
	room := NewPreviewRoom()
	for _, name := range []string{"", " a", "a "} {
		if _, err := room.Stage(name, "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X"); err == nil {
			t.Errorf("accepted name %q", name)
		}
	}
	if len(room.Preview(PreviewAll)) != 0 {
		t.Fatal("bad names created pending entries")
	}
	if _, err := room.Stage("proof", "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X"); err != nil {
		t.Fatal(err)
	}
	if !room.Withdraw("proof") || room.Withdraw("proof") {
		t.Error("unexpected withdrawal result")
	}
	if n, err := room.Apply(); n != 0 || err != nil {
		t.Errorf("empty apply: %d %v", n, err)
	}
}
func TestRoomCopiesAndOrder(t *testing.T) {
	r := NewPreviewRoom()
	for _, key := range []string{"gamma", "alpha", "beta"} {
		if _, e := r.Stage(key, "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X"); e != nil {
			t.Fatal(e)
		}
	}
	p := r.Preview(PreviewAll)
	if len(p) != 3 || p[0].Label != "alpha" || p[1].Label != "beta" {
		t.Fatalf("unstable preview: %+v", p)
	}
	p[0].New = "not stored"
	if _, e := r.Apply(); e != nil {
		t.Fatal(e)
	}
	snap := r.Snapshot()
	if snap["alpha"] != "30 60 90 120 150 180 210 240 270 300" {
		t.Errorf("preview aliasing: %q", snap["alpha"])
	}
	delete(snap, "alpha")
	if _, ok := r.Snapshot()["alpha"]; !ok {
		t.Error("snapshot aliasing")
	}
}

func TestPrintedCardFrameScores(t *testing.T) {
	r := NewPreviewRoom()
	rc, e := r.Stage("lane", strings.Repeat("X\n", 9)+"X X X")
	if e != nil || rc.Issue != "" {
		t.Fatalf("stage: %+v, %v", rc, e)
	}
	if _, e = r.Apply(); e != nil {
		t.Fatal(e)
	}
	for _, frame := range []int{1, 5, 10} {
		v, e := r.FrameGain("lane", frame)
		if e != nil || v != 30 {
			t.Errorf("frame %d: %d %v", frame, v, e)
		}
	}
	if _, e = r.FrameGain("lane", 0); e == nil {
		t.Error("frame zero accepted")
	}
}
