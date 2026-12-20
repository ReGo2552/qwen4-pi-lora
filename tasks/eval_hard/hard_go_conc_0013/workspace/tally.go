package panelvote

import "errors"

var ErrNoAgreement = errors.New("no agreeing captions")
var ErrThreshold = errors.New("invalid quorum")

type vote struct {
	value string
	err   error
}
type tally struct {
	remaining, need, most int
	counts                map[string]int
}

func (t *tally) record(v vote) (bool, string, error) {
	t.remaining--
	if v.err == nil {
		t.counts[v.value]++
		n := 0
		for _, p := range t.counts {
			n += p
		}
		t.most = max(t.most, n)
		if n >= t.need {
			return true, v.value, nil
		}
	}
	if t.remaining == 0 {
		return true, "", ErrNoAgreement
	}
	return false, "", nil
}
