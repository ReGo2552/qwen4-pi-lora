package overtonebay

func Conflict(a, b Job) bool {
	return a.Bay <= b.Bay && octave(a.Tone, b.Tone) && (a.Live != 0 || b.Live != 0)
}
