package framedisposal

import (
	"bytes"
	"strings"
)

func materializeFrameDisposal(doc document) (string, error) {

	canvas := bytes.Repeat([]byte{'.'}, doc.Width)
	var frames []string
	for _, f := range doc.Frames {
		before := canvas
		for j := 0; j < len(f.Pixels); j++ {
			if f.Blend == "source" || f.Pixels[j] != '.' {
				canvas[f.X+j] = f.Pixels[j]
			}
		}
		frames = append(frames, string(canvas))
		switch f.Dispose {
		case "previous":
			copy(canvas, before)
		case "background":
			for j := range f.Pixels {
				canvas[f.X+j] = '.'
			}
		}
	}
	return strings.Join(frames, "/"), nil
}

// FrameDisposal reports the outcome for a complete input; failed parses never return partial data.
func FrameDisposal(raw string) (string, error) {
	doc, err := decodeFrameDisposal(raw)
	if err != nil {
		return "", err
	}
	return materializeFrameDisposal(doc)
}
