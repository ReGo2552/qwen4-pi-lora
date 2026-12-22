package endingitinerary

import (
	"encoding/xml"
	"fmt"
)

type bar struct {
	Number            string
	Forward, Backward bool
	Ending            int
}
type document []bar
type notation struct {
	Parts []struct {
		Bars []struct {
			Number string `xml:"number,attr"`
			Lines  []struct {
				Repeat struct {
					Dir string `xml:"direction,attr"`
				} `xml:"repeat"`
				Ending struct {
					N    string `xml:"number,attr"`
					Kind string `xml:"type,attr"`
				} `xml:"ending"`
			} `xml:"barline"`
		} `xml:"measure"`
	} `xml:"part"`
}

func decodeEndingItinerary(raw string) (document, error) {

	var src notation
	if e := xml.Unmarshal([]byte(raw), &src); e != nil {
		return nil, e
	}
	if len(src.Parts) != 1 || len(src.Parts[0].Bars) == 0 {
		return nil, fmt.Errorf("need one nonempty part")
	}
	var out document
	names := map[string]bool{}
	for _, m := range src.Parts[0].Bars {
		if m.Number == "" || names[m.Number] {
			return nil, fmt.Errorf("invalid measure label")
		}
		names[m.Number] = true
		b := bar{Number: m.Number}
		for _, line := range m.Lines {
			switch line.Repeat.Dir {
			case "":
			case "forward":
				b.Forward = true
			case "backward":
				b.Backward = true
			default:
				return nil, fmt.Errorf("repeat")
			}
			if line.Ending.Kind != "" {
				if line.Ending.Kind != "start" || (line.Ending.N != "1" && line.Ending.N != "2") {
					return nil, fmt.Errorf("ending")
				}
				b.Ending = 1
			}
		}
		out = append(out, b)
	}
	return out, nil
}
