package scalakeypitch

import (
	"fmt"
)

func describeScalaKeyPitch(doc scale) (string, error) {

	size := len(doc.notes)
	oct, deg := doc.key/size, doc.key%size
	if deg < 0 {
		deg += size
	}
	cents := float64(oct) * doc.notes[size-1]
	if deg != 0 {
		cents += doc.notes[deg-1]
	}
	return fmt.Sprintf("%.3f", cents), nil

}

// ScalaKeyPitch validates a complete document before releasing the resulting report.
func ScalaKeyPitch(raw string) (string, error) {
	doc, err := parseScalaKeyPitch(raw)
	if err != nil {
		return "", err
	}
	return describeScalaKeyPitch(doc)
}
