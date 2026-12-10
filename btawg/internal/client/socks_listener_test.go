package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/socks"
)

func TestManagedAcceptLoopRecoversFromTemporaryError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server, peer := net.Pipe()
		defer peer.Close()
		defer server.Close()
		if err := peer.SetDeadline(time.Now().Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		ln := &scriptedSOCKSListener{closed: make(chan struct{})}
		var calls int
		ln.accept = func() (net.Conn, error) {
			calls++
			switch calls {
			case 1:
				return nil, &net.OpError{Op: "accept", Err: os.NewSyscallError("accept", syscall.EMFILE)}
			case 2:
				return server, nil
			default:
				<-ln.closed
				return nil, net.ErrClosed
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		m := &managed{ctx: ctx, cancel: cancel, slots: []managedSlot{{ln: ln}}}
		defer m.Close()
		m.replace(0, socks.NewServer(nil, nil))
		m.wg.Go(func() { m.acceptLoop(&m.slots[0]) })
		if _, err := peer.Write([]byte{5, 1, 0}); err != nil {
			t.Fatalf("managed proxy did not accept after EMFILE: %v", err)
		}
		var reply [2]byte
		if _, err := io.ReadFull(peer, reply[:]); err != nil || reply != [2]byte{5, 0} {
			t.Fatalf("managed SOCKS greeting = %x, %v", reply, err)
		}
	})
}

func TestForegroundSOCKSListenerFailureCancelsTunnel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		tunnelStarted := make(chan struct{})
		tunnelStopped := make(chan struct{})
		c := &Client{
			cfg: config.ClientConfig{
				Transport:    config.ModeReqTCP,
				ServerIP:     "192.0.2.1",
				ServerPubKey: fmt.Sprintf("%064x", 1),
			},
			disc: func(ctx context.Context) ([]netip.AddrPort, error) {
				close(tunnelStarted)
				<-ctx.Done()
				close(tunnelStopped)
				return nil, ctx.Err()
			},
		}
		ln := &scriptedSOCKSListener{
			closed: make(chan struct{}),
			accept: func() (net.Conn, error) {
				<-tunnelStarted
				return nil, fmt.Errorf("unexpected listener closure: %w", net.ErrClosed)
			},
		}
		err := c.runWithSOCKS(ctx, ln)
		if !errors.Is(err, net.ErrClosed) {
			t.Fatalf("foreground returned %v, want the terminal listener error", err)
		}
		if ctx.Err() != nil {
			t.Fatalf("foreground needed the test watchdog to exit: %v", ctx.Err())
		}
		select {
		case <-tunnelStopped:
		default:
			t.Fatal("foreground returned without stopping the tunnel")
		}
	})
}

func TestForegroundSOCKSListenerClosesOnShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		c := &Client{cfg: config.ClientConfig{Transport: config.ModeWG, ServerIP: "192.0.2.1"}}
		ln := &scriptedSOCKSListener{closed: make(chan struct{})}
		ln.accept = func() (net.Conn, error) {
			<-ln.closed
			return nil, net.ErrClosed
		}
		done := make(chan error, 1)
		go func() { done <- c.runWithSOCKS(ctx, ln) }()
		synctest.Wait()
		cancel()
		if err := <-done; err != nil {
			t.Fatalf("foreground returned %v on normal shutdown", err)
		}
		select {
		case <-ln.closed:
		default:
			t.Fatal("foreground returned with listener still open")
		}
	})
}

type scriptedSOCKSListener struct {
	accept func() (net.Conn, error)
	closed chan struct{}
	once   sync.Once
}

func (l *scriptedSOCKSListener) Accept() (net.Conn, error) { return l.accept() }
func (l *scriptedSOCKSListener) Addr() net.Addr            { return &net.TCPAddr{} }
func (l *scriptedSOCKSListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}
