package captions

import (
	"fmt"
	"strconv"
	"strings"
)

type Rate struct {
	Num int `json:"num"`
	Den int `json:"den"`
}

func (r Rate) Valid() bool { return r.Num >= 1 && r.Num <= 100000 && r.Den >= 1 && r.Den <= 10000 }
func ParseRate(s string) (Rate, error) {
	xs := strings.Split(s, "/")
	if len(xs) > 2 {
		return Rate{}, fmt.Errorf("expected numerator[/denominator]")
	}
	n, err := strconv.Atoi(xs[0])
	if err != nil {
		return Rate{}, err
	}
	d := 1
	if len(xs) == 2 {
		d, err = strconv.Atoi(xs[1])
		if err != nil {
			return Rate{}, err
		}
	}
	r := Rate{n, d}
	if !r.Valid() {
		return Rate{}, fmt.Errorf("invalid frame rate")
	}
	return r, nil
}
func (r Rate) Millis(frame int) (int64, error) {
	if !r.Valid() || frame < 0 || frame > 900000000 {
		return 0, fmt.Errorf("unsupported frame/rate")
	}
	return int64(frame) * int64(r.Den) * 1000 / int64(r.Num), nil
}
func (r Rate) Stamp(frame int) (string, error) {
	ms, err := r.Millis(frame)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000), nil
}
func ParseStamp(s string) (int64, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid timestamp")
	}
	sub := strings.Split(parts[2], ".")
	if len(sub) != 2 || len(sub[1]) != 3 {
		return 0, fmt.Errorf("expected milliseconds")
	}
	chunks := []string{parts[0], parts[1], sub[0], sub[1]}
	nums := []int64{}
	for _, p := range chunks {
		if len(p) < 2 {
			return 0, fmt.Errorf("short timestamp field")
		}
		for _, ch := range p {
			if ch < '0' || ch > '9' {
				return 0, fmt.Errorf("nondigit timestamp")
			}
		}
		v, err := strconv.ParseInt(p, 10, 32)
		if err != nil {
			return 0, err
		}
		nums = append(nums, v)
	}
	if nums[1] >= 60 || nums[2] >= 60 {
		return 0, fmt.Errorf("minute or second outside range")
	}
	return ((nums[0]*60+nums[1])*60+nums[2])*1000 + nums[3], nil
}
