package notebooktabs

import (
	"reflect"
	"testing"
)

func TestRecalledWindowDoesNotEditOtherWindows(t *testing.T) {
	var m Memo
	var original, a, b Page
	original.Input("touch", 2)
	original.Input("touch", 5)
	m.Remember(7, &original)
	if !m.Recall(7, &a) {
		t.Fatal("missing memo")
	}
	a.Input("tabclose", 2)
	if !m.Recall(7, &b) {
		t.Fatal("second recall")
	}
	if got := b.Input("list", 0); !reflect.DeepEqual(got, []int{5, 2}) {
		t.Fatalf("recall leaked mutation: %v", got)
	}
}
