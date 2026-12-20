package stitchnumber

import (
	"context"
	"testing"
	"time"
)

func TestPointsAfterCalibrationChannelCloses(t *testing.T) {
	cal, pts := make(chan int), make(chan int)
	out := make(chan int, 2)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Align(ctx, cal, pts, func(n int) { out <- n }) }()
	cal <- 4
	close(cal)
	select {
	case pts <- 6:
	case <-done:
		t.Fatal("closed calibrator killed the points channel")
	case <-ctx.Done():
		t.Fatal("points blocked")
	}
	close(pts)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if len(out) != 1 || <-out != 2 {
		t.Fatal("last axis not retained")
	}
}
