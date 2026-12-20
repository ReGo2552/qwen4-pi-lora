package indexcomb

type Job struct{ File, Prefix, Digits, Modify int }

func begins(a, b Job) bool {
	if a.Digits > b.Digits {
		return false
	}
	n := b.Prefix
	for j := b.Digits; j > a.Digits; j-- {
		n /= 100
	}
	return a.Digits == 0 || a.Prefix == n
}
