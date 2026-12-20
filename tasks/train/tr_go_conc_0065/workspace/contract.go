package cassetteend

import (
	"context"
	"errors"
	"io"
)

type Cassette = io.ReadCloser

var readCassette = readStaticCassette

func ReadOwned(ctx context.Context, r Cassette) ([]byte, error) { return readCassette(ctx, r) }

// Static mode handles a non-interruptible local read. It declines ownership
// for further reads when the caller requires live interruption; it still closes.
var errNoLiveRead = errors.New("live cassette reads not supported")

func readStaticCassette(ctx context.Context, r Cassette) ([]byte, error) {
	defer r.Close()
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if ctx.Done() != nil {
		return nil, errNoLiveRead
	}
	return io.ReadAll(r)
}
