package socks

import (
	"context"
	"errors"
	"net"
	"time"
)

// AcceptWithRetry retries temporary Accept errors with capped backoff. The
// caller still owns ln and must close it to unblock a pending Accept on shutdown.
func AcceptWithRetry(ctx context.Context, ln net.Listener) (net.Conn, error) {
	for delay := 5 * time.Millisecond; ; delay = min(2*delay, time.Second) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		c, err := ln.Accept()
		if err == nil || errors.Is(err, net.ErrClosed) {
			return c, err
		}
		// Like net/http, rely on the network error's accept-specific
		// classification, not a local list of platform error codes.
		var ne net.Error
		if !errors.As(err, &ne) || !ne.Temporary() {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}
