package auditionpanic

type Check func() int
type Reading struct {
	Level  int
	Failed bool
}

var measureSounds = previewLevels

func Measure(checks []Check) []Reading { return measureSounds(checks) }

// A preview reads levels one at a time, and leaves uncabled channels as zero.
func previewLevels(checks []Check) []Reading {
	result := make([]Reading, len(checks))
	for i, check := range checks {
		if check == nil {
			continue
		}
		func() {
			defer func() {
				if recover() != nil {
					result[i].Failed = true
				}
			}()
			result[i].Level = check()
		}()
	}
	return result
}
