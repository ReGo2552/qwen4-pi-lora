package main

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestHoldoutSprites(t *testing.T) {
	img := image.NewNRGBA(image.Rect(-9, 6, 5, 20))
	img.SetNRGBA(-4, 7, color.NRGBA{R: 2, A: 99})
	img.SetNRGBA(1, 13, color.NRGBA{A: 18})
	img.SetNRGBA(-8, 7, color.NRGBA{A: 255})
	sub := img.SubImage(image.Rect(-6, 7, 3, 14))
	saved := append([]byte(nil), img.Pix...)
	for _, tc := range []struct {
		q    uint8
		want image.Rectangle
	}{{0, image.Rect(-4, 7, 2, 14)}, {18, image.Rect(-4, 7, 2, 14)}, {99, image.Rect(-4, 7, -3, 8)}, {100, image.Rectangle{}}, {255, image.Rectangle{}}} {
		if got := AlphaBounds(sub, tc.q); got != tc.want {
			t.Errorf("threshold %d: %v != %v", tc.q, got, tc.want)
		}
	}
	if !bytes.Equal(saved, img.Pix) {
		t.Error("sprite changed")
	}
}
