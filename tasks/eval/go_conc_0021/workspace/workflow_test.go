package printjobs

import (
	"slices"
	"testing"
)

type printRun struct{ jobs []Job }

func runPrinter(q *Queue, budget int) printRun {
	r := printRun{}
	for range budget {
		j, ok := q.Next()
		if !ok {
			break
		}
		r.jobs = append(r.jobs, j)
	}
	return r
}
func TestMorningPrinter(t *testing.T) {
	q := New()
	q.Offer("catalog", 1)
	q.Offer("urgent ticket", 7)
	q.Offer("poster", 2)
	q.Offer("old proof", 3)
	if !q.Cancel("old proof") {
		t.Fatal("missing proof")
	}
	early := runPrinter(q, 2)
	if !slices.Equal(early.jobs, []Job{{"urgent ticket", 7}, {"poster", 2}}) {
		t.Fatal(early)
	}
	if q.Len() != 1 {
		t.Fatal(q.Len())
	}
	late := runPrinter(q, 10)
	if !slices.Equal(late.jobs, []Job{{"catalog", 1}}) || q.Len() != 0 {
		t.Fatal(late, q.Len())
	}
}
func TestEveningCanceledJobs(t *testing.T) {
	q := New()
	for _, id := range []string{"map", "draft", "cover"} {
		q.Offer(id, -1)
	}
	q.Cancel("draft")
	got := runPrinter(q, 3)
	if !slices.Equal(got.jobs, []Job{{"map", -1}, {"cover", -1}}) {
		t.Fatal(got)
	}
}
