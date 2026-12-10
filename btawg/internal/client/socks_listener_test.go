package client

import (
	"context"
	"io"
	"net"
	"os"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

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
