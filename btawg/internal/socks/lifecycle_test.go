package socks

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestNegotiationDeadline(t *testing.T) {
	for _, viaListener := range []bool{false, true} {
		entry := "ServeConn"
		if viaListener {
			entry = "Serve"
		}
		t.Run(entry, func(t *testing.T) {
			for _, phase := range []string{"greeting", "auth", "request", "across phases"} {
				t.Run(phase, func(t *testing.T) {
					synctest.Test(t, func(t *testing.T) {
						ctx, cancel := context.WithCancel(t.Context())
						defer cancel()
						proxy := NewServer(nil, nil).WithCredentials("u", "p")
						started := time.Now()
						c := startPipeSession(t, ctx, proxy, viaListener)
						if phase == "greeting" {
							sendBytes(t, c, 5, 1)
						} else {
							if phase == "across phases" {
								sendBytes(t, c, 5)
								time.Sleep(6 * time.Second)
								sendBytes(t, c, 1, 2)
							} else {
								sendBytes(t, c, 5, 1, 2)
							}
							expectBytes(t, c, 5, 2)
							if phase == "auth" {
								sendBytes(t, c, 1, 1, 'u', 1)
							} else {
								sendBytes(t, c, 1, 1, 'u', 1, 'p')
								expectBytes(t, c, 1, 0)
								sendBytes(t, c, 5, 1, 0, 1, 127)
							}
						}

						if err := c.SetReadDeadline(started.Add(11 * time.Second)); err != nil {
							t.Fatal(err)
						}
						// Let the server finish its best-effort failure reply without
						// making a peer read available for that write.
						time.Sleep(time.Until(started.Add(10500 * time.Millisecond)))
						synctest.Wait()
						expectPeerClosed(t, c)
						if ctx.Err() != nil {
							t.Fatalf("session context ended: %v", ctx.Err())
						}
					})
				})
			}
		})
	}
}

func TestNegotiationCancellation(t *testing.T) {
	for _, cancelByDeadline := range []bool{false, true} {
		name := "cancel"
		if cancelByDeadline {
			name = "context deadline"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				makeCtx := func() (context.Context, context.CancelFunc) {
					if cancelByDeadline {
						return context.WithTimeout(t.Context(), time.Second)
					}
					return context.WithCancel(t.Context())
				}
				ctx, cancel := makeCtx()
				defer cancel()
				c := startPipeSession(t, ctx, NewServer(nil, nil), false)
				if err := c.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
					t.Fatal(err)
				}
				sendBytes(t, c, 5)
				if cancelByDeadline {
					time.Sleep(2 * time.Second)
				} else {
					cancel()
				}
				synctest.Wait()
				expectPeerClosed(t, c)
			})
		})
	}
}

func TestNegotiationDeadlineClearedBeforeRoutingAndRelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		upstream, origin := net.Pipe()
		defer origin.Close()
		defer upstream.Close()
		server, c := net.Pipe()
		defer c.Close()
		if err := c.SetDeadline(time.Now().Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		tracked := &deadlineConn{Conn: server}
		up := NewServer(func(_ context.Context, network, addr string) (net.Conn, error) {
			tracked.expectCleared(t, "dial")
			if network != "tcp" || addr != "127.0.0.1:80" {
				t.Errorf("dial = %s %s", network, addr)
			}
			time.Sleep(12 * time.Second)
			return upstream, nil
		}, nil)
		proxy := NewBalancer(func() (*Server, context.Context) {
			tracked.expectCleared(t, "route selection")
			time.Sleep(12 * time.Second)
			return up, ctx
		}).WithCredentials("u", "p")
		go proxy.ServeConn(ctx, tracked)
		for _, b := range []byte{5, 1, 2} {
			sendBytes(t, c, b)
		}
		expectBytes(t, c, 5, 2)
		for _, b := range []byte{1, 1, 'u', 1, 'p'} {
			sendBytes(t, c, b)
		}
		expectBytes(t, c, 1, 0)
		for _, b := range []byte{5, 1, 0, 1, 127, 0, 0, 1, 0, 80} {
			sendBytes(t, c, b)
		}
		expectBytes(t, c, 5, 0, 0, 1, 0, 0, 0, 0, 0, 0)

		time.Sleep(12 * time.Second)
		if err := origin.SetDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		sendBytes(t, c, 'a')
		expectBytes(t, origin, 'a')
		sendBytes(t, origin, 'b')
		expectBytes(t, c, 'b')
		cancel()
		synctest.Wait()
		expectPeerClosed(t, c)
		expectPeerClosed(t, origin)
	})
}

func TestNegotiationDeadlineClearedBeforeUDPAssociation(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		tracked := &deadlineConn{Conn: conn}
		s := NewServer(nil, func(context.Context) (net.PacketConn, error) {
			tracked.expectCleared(t, "UDP association setup")
			return net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		})
		s.ServeConn(ctx, tracked)
	}()
	defer func() {
		cancel()
		_ = ln.Close()
		<-done
	}()
	c, err := net.DialTimeout("tcp4", ln.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	sendBytes(t, c, 5, 1, 0)
	expectBytes(t, c, 5, 0)
	for _, b := range []byte{5, 3, 0, 1, 0, 0, 0, 0, 0, 0} {
		sendBytes(t, c, b)
	}
	expectBytes(t, c, 5, 0, 0, 1, 127, 0, 0, 1)
	var port [2]byte
	if _, err := io.ReadFull(c, port[:]); err != nil || port == [2]byte{} {
		t.Fatalf("UDP relay port = %x, %v", port, err)
	}
	cancel()
	expectPeerClosed(t, c)
}

// Only the handler and the callbacks it invokes access the tracked deadline.
type deadlineConn struct {
	net.Conn
	deadline time.Time
}

func (c *deadlineConn) SetDeadline(deadline time.Time) error {
	c.deadline = deadline
	return c.Conn.SetDeadline(deadline)
}

func (c *deadlineConn) expectCleared(t *testing.T, phase string) {
	t.Helper()
	if !c.deadline.IsZero() {
		t.Errorf("negotiation deadline still set during %s", phase)
	}
}

func startPipeSession(t *testing.T, ctx context.Context, proxy *Server, viaListener bool) net.Conn {
	t.Helper()
	c, peer := net.Pipe()
	t.Cleanup(func() { _ = peer.Close() })
	if err := peer.SetDeadline(time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if viaListener {
		ln := &pipeListener{conns: make(chan net.Conn, 1), closed: make(chan struct{})}
		ln.conns <- c
		go func() {
			if err := proxy.Serve(ctx, ln); err != nil {
				t.Errorf("Serve: %v", err)
			}
		}()
	} else {
		go proxy.ServeConn(ctx, c)
	}
	return peer
}

type pipeListener struct {
	conns  chan net.Conn
	closed chan struct{}
	once   sync.Once
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (l *pipeListener) Addr() net.Addr { return &net.TCPAddr{} }

func sendBytes(t *testing.T, c net.Conn, b ...byte) {
	t.Helper()
	if _, err := c.Write(b); err != nil {
		t.Fatalf("write %x: %v", b, err)
	}
}

func expectBytes(t *testing.T, c net.Conn, want ...byte) {
	t.Helper()
	got := make([]byte, len(want))
	if _, err := io.ReadFull(c, got); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("reply = %x, %v; want %x", got, err, want)
	}
}

func expectPeerClosed(t *testing.T, c net.Conn) {
	t.Helper()
	_, err := c.Read(make([]byte, 1))
	if errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("proxy connection stayed open until the test-side deadline")
	}
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected peer close, got %v", err)
	}
}
