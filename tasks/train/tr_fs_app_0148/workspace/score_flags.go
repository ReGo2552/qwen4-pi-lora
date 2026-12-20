package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func readScoreFlags(raw string) []string {

	votes := map[string]map[string]int{}
	for _, s := range records(raw) {
		p := strings.Fields(s)
		if len(p) != 3 {
			continue
		}
		n, e := strconv.Atoi(p[2])
		if e != nil || n < 0 || n > 10 {
			continue
		}
		if votes[p[1]] == nil {
			votes[p[1]] = map[string]int{}
		}
		votes[p[1]][p[0]] = n
	}
	var out []string
	for k, vs := range votes {
		var nums []int
		for _, v := range vs {
			nums = append(nums, v)
		}
		sort.Ints(nums)
		if len(nums) > 3 {
			nums = nums[1 : len(nums)-1]
		}
		sum := 0
		for _, v := range nums {
			sum += v
		}
		out = append(out, fmt.Sprintf("%s:%d/%d", k, sum, len(nums)))
	}
	sort.Strings(out)
	return out

}

func records(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if val := strings.TrimSpace(part); val != "" {
			out = append(out, val)
		}
	}
	return out
}
