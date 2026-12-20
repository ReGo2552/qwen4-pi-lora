package sgfmainline

import (
	"strings"
)

func describeSgfMainline(doc *tree) (string, error) {

	var log []string
	for branch := doc; branch != nil; {
		for _, node := range branch.nodes {
			for _, move := range node {
				if len(move) == 2 {
					move += "pass"
				}
				log = append(log, move)
			}
		}
		if len(branch.children) == 0 {
			break
		}
		branch = branch.children[len(branch.children)-1]
	}
	return strings.Join(log, " "), nil

}

// SgfMainline validates a complete document before releasing the resulting report.
func SgfMainline(raw string) (string, error) {
	doc, err := parseSgfMainline(raw)
	if err != nil {
		return "", err
	}
	return describeSgfMainline(doc)
}
