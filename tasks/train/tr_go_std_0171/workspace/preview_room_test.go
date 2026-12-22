package strippredictor

import (
	"testing"
)

func TestRoomStagesBeforeApplying(t *testing.T) {
	room := NewPreviewRoom()
	change, err := room.Stage("folio", "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}")
	if err != nil || change.Issue != "" || change.HadOld || change.New != "1020" {
		t.Fatalf("first stage: %+v, %v", change, err)
	}
	if len(room.Snapshot()) != 0 {
		t.Fatal("proposal changed the committed state")
	}
	n, err := room.Apply()
	if n != 1 || err != nil {
		t.Fatalf("apply: %d, %v", n, err)
	}
	second, err := room.Stage("folio", "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}")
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
	if _, err := room.Stage("unrelated", "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}"); err != nil {
		t.Fatal(err)
	}
	bad, err := room.Stage("broken", "{\"Width\":1,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":1,\"Strips\":[\"ff\",\"ab\"]}")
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
	fixed, err := room.Stage("broken", "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}")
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
		if _, err := room.Stage(name, "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}"); err == nil {
			t.Errorf("accepted name %q", name)
		}
	}
	if len(room.Preview(PreviewAll)) != 0 {
		t.Fatal("bad names created pending entries")
	}
	if _, err := room.Stage("proof", "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}"); err != nil {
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
		if _, e := r.Stage(key, "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}"); e != nil {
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
	if snap["alpha"] != "1020" {
		t.Errorf("preview aliasing: %q", snap["alpha"])
	}
	delete(snap, "alpha")
	if _, ok := r.Snapshot()["alpha"]; !ok {
		t.Error("snapshot aliasing")
	}
}

func TestSampleUsesCommittedMultichannelFrame(t *testing.T) {
	r := NewPreviewRoom()
	src := "{\"Width\":2,\"Channels\":3,\"RowsPerStrip\":1,\"Predictor\":1,\"Strips\":[\"0a0b0c1e1f20\"]}"
	rc, err := r.Stage("detail", src)
	if err != nil || rc.Issue != "" {
		t.Fatalf("stage %v: %v", rc, err)
	}
	if _, err := r.Sample("detail", 0, 1, 1, 3); err == nil {
		t.Fatal("uncommitted frame exposed")
	}
	if _, err := r.Apply(); err != nil {
		t.Fatal(err)
	}
	b, err := r.Sample("detail", 0, 1, 1, 3)
	if err != nil || b != 0x1f {
		t.Fatalf("second pixel, green channel: got %02x, %v", b, err)
	}
	if _, err = r.Sample("detail", 0, 2, 0, 3); err == nil {
		t.Fatal("pixel beyond the row")
	}
}
