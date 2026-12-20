package ringkiosk

type Job struct{ Kiosk, Sector, Mode int }

func sectors(j Job) []int {
	n := (j.Sector%8 + 8) % 8
	if j.Mode > 0 {
		return []int{n, n + 1}
	}
	return []int{n}
}
