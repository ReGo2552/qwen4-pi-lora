package twowires

import (
	"context"
	"slices"
	"testing"
)

// Scanner integration: a parcel number is meaningful only within one station.
type scanSummary struct {
	byStation map[string][]int
	rows      int
}

func summarize(ctx context.Context, l, r <-chan Event) scanSummary {
	report := scanSummary{byStation: map[string][]int{}}
	for e := range Merge(ctx, l, r) {
		report.rows++
		report.byStation[e.Station] = append(report.byStation[e.Station], e.Serial)
	}
	return report
}
func TestNorthStationReport(t *testing.T) {
	input := make(chan Event, 5)
	for _, receipt := range []Event{{"north", 100}, {"south", 2}, {"north", 101}, {"south", 9}, {"north", 150}} {
		input <- receipt
	}
	close(input)
	view := summarize(context.Background(), input, nil)
	if view.rows != 5 {
		t.Fatal("rows", view.rows)
	}
	for _, station := range []struct {
		name    string
		serials []int
	}{{"north", []int{100, 101, 150}}, {"south", []int{2, 9}}} {
		if !slices.Equal(view.byStation[station.name], station.serials) {
			t.Errorf("%s: %v", station.name, view.byStation[station.name])
		}
	}
	if _, present := view.byStation["east"]; present {
		t.Fatal("phantom station")
	}
}
func TestEmptyShift(t *testing.T) {
	input := make(chan Event)
	close(input)
	report := summarize(context.Background(), input, nil)
	if report.rows != 0 || len(report.byStation) != 0 {
		t.Fatal(report)
	}
}
