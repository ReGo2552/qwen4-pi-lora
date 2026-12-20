package vcardnameparts

import (
	"encoding/json"
	"fmt"
	"strings"
)

func VcardNameParts(raw string) (string, error) {

	parts := [][]string{}
	var row []string
	var val strings.Builder
	escaped := false
	flush := func() { row = append(row, val.String()); val.Reset() }
	for _, r := range raw {
		if escaped {
			switch r {
			case ';', '\\':
				val.WriteRune(r)
			case ',':
				flush()
			case 'n', 'N':
				val.WriteByte('\n')
			default:
				return "", fmt.Errorf("unknown escape")
			}
			escaped = false
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case ',':
			flush()
		case ';':
			flush()
			parts = append(parts, row)
			row = nil
		default:
			val.WriteRune(r)
		}
	}
	if escaped {
		return "", fmt.Errorf("trailing escape")
	}
	flush()
	parts = append(parts, row)
	if len(parts) != 5 {
		return "", fmt.Errorf("five name components required")
	}
	out, e := json.Marshal(parts)
	return string(out), e

}
