package socks

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"reflect"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

func TestServeRetriesTemporaryAccept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		server, peer := net.Pipe()
		defer server.Close()
		defer peer.Close()
		if err := peer.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		var attempts []time.Duration
		temporary := fmt.Errorf("script: %w", &net.OpError{
			Op: "accept", Err: os.NewSyscallError("accept", syscall.EMFILE),
		})
		terminal := errors.New("terminal accept failure")
		ln := &scriptedAcceptListener{
			pipeListener: &pipeListener{closed: make(chan struct{})},
			accept: func() (net.Conn, error) {
				attempts = append(attempts, time.Since(start))
				switch len(attempts) {
				case 11:
					return server, nil
				case 13:
					return nil, terminal
				default:
					return nil, temporary
				}
			},
		}
		done := make(chan error, 1)
		go func() { done <- NewServer(nil, nil).Serve(ctx, ln) }()
		if err := <-done; !errors.Is(err, terminal) {
			t.Fatalf("Serve returned %v, want terminal listener error", err)
		}
		wantMS := []int{0, 5, 15, 35, 75, 155, 315, 635, 1275, 2275, 3275, 3275, 3280}
		var gotMS []int
		for _, attempt := range attempts {
			gotMS = append(gotMS, int(attempt/time.Millisecond))
		}
		if !reflect.DeepEqual(gotMS, wantMS) {
			t.Fatalf("Accept times (ms) = %v, want %v", gotMS, wantMS)
		}
		// Even a terminal Accept failure must not stop already admitted
		// sessions on a standalone server while their context is live.
		sendBytes(t, peer, 5, 1, 0)
		expectBytes(t, peer, 5, 0)
	})
}

func TestServeCancellationInterruptsAcceptBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		start := time.Now()
		var calls int
		ln := &scriptedAcceptListener{
			pipeListener: &pipeListener{closed: make(chan struct{})},
			accept: func() (net.Conn, error) {
				calls++
				return nil, &net.OpError{Op: "accept", Err: os.NewSyscallError("accept", syscall.EMFILE)}
			},
		}
		done := make(chan error, 1)
		go func() { done <- NewServer(nil, nil).Serve(ctx, ln) }()
		synctest.Wait()
		cancel()
		if err := <-done; err != nil {
			t.Fatalf("Serve returned %v on cancellation", err)
		}
		if calls != 1 || time.Since(start) != 0 {
			t.Fatalf("cancellation waited %v and made %d attempts", time.Since(start), calls)
		}
	})
}

type scriptedAcceptListener struct {
	*pipeListener
	accept func() (net.Conn, error)
}

func (l *scriptedAcceptListener) Accept() (net.Conn, error) { return l.accept() }
