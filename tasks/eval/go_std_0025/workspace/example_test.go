package main

import (
	"image"
	"image/color"
	"testing"
)

func TestExampleSprite(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 9, 7))
	img.SetNRGBA(1, 3, color.NRGBA{A: 100})
	img.SetNRGBA(5, 2, color.NRGBA{A: 128})
	want := image.Rect(1, 2, 6, 4)
	if got := AlphaBounds(img, 50); got != want {
		t.Errorf("%v != %v", got, want)
	}
}
