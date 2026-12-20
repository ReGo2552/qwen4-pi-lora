package main

import (
	"image"
)

func AlphaBounds(img image.Image, threshold uint8) image.Rectangle {
	b := img.Bounds()
	var result image.Rectangle
	found := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			level := uint8(a >> 8)
			if level == 0 || level < threshold {
				continue
			}
			dot := image.Rect(x-b.Min.X, y-b.Min.Y, x-b.Min.X+1, y-b.Min.Y+1)
			if !found {
				result = dot
				found = true
			} else {
				result = result.Union(dot)
			}
		}
	}
	return result
}
