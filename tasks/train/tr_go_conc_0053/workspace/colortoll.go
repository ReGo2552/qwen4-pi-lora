package colortoll

import (
	"context"
)

func Census(ctx context.Context, g [3]<-chan int) (Sample, error) {
	var r Sample
	for g[0] != nil || g[1] != nil || g[2] != nil {
		var v, k int
		var ok bool
		select {
		case <-ctx.Done():
			return r, ctx.Err()
		case v, ok = <-g[0]:
			k = 0
		case v, ok = <-g[1]:
			k = 1
		case v, ok = <-g[2]:
			k = 2
		}
		if !ok {
			g[k] = nil
		}
		if ok {
			r.Total += v
			r.Count++
		}
	}
	return r, nil
}
