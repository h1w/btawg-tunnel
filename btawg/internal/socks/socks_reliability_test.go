package socks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

const reliabilityDeadline = 5 * time.Second

func TestSOCKSReliabilitySmoke(t *testing.T) {
	t.Run("MixedConnectAndHalfClose", func(t *testing.T) {
		runSOCKSReliabilityMix(t, 1, 4)
	})
	t.Run("ReplaceBackpressuredPath", testSOCKSReliabilityBackpressure)
	t.Run("CancelAcceptedNegotiation", testSOCKSReliabilityNegotiation)
}

// From btawg: SOCKS_RELIABILITY_SOAK=1 go test -count=1 -v -timeout=60s ./internal/socks -run '^TestSOCKSReliabilitySoak$'
func TestSOCKSReliabilitySoak(t *testing.T) {
	if os.Getenv("SOCKS_RELIABILITY_SOAK") != "1" {
		t.Skip("set SOCKS_RELIABILITY_SOAK=1 to run the fixed 320-connection soak")
	}
	runSOCKSReliabilityMix(t, 32, 8)
}

func runSOCKSReliabilityMix(t *testing.T, waves, normalPerWave int) {
	start := time.Now()
	fixture := newReliabilityFixture(t)
	server := NewServer(fixture.dial, nil)
	const (
		requestSize = 257
		normalSize  = 4096
		slowSize    = 512 << 10
		largeSize   = 2 << 20
		prefixSize  = 1024
	)
	var opened, completed, uploaded, downloaded int
	for wave := 0; wave < waves; wave++ {
		t.Run(fmt.Sprintf("wave-%02d", wave+1), func(t *testing.T) {
			open := func(size int) (*reliabilitySession, []byte) {
				t.Helper()
				session := fixture.connect(t, server)
				opened++
				request := reliabilityPayload(opened, requestSize)
				// The origin doesn't send its response until it sees the client's FIN.
				// Closing both directions on that FIN would truncate the response.
				reliabilityCheck(t, reliabilityWriteFIN(session.client, request))
				uploaded += reliabilityRead(t, session.origin, request)
				reliabilityEOF(t, session.origin)
				return session, reliabilityPayload(opened+97, size)
			}
			type transfer struct {
				session *reliabilitySession
				rest    []byte
				written chan error
			}
			startResponse := func(size int) transfer {
				t.Helper()
				session, response := open(size)
				reliabilityCheck(t, reliabilityWrite(session.origin, response[:prefixSize]))
				downloaded += reliabilityRead(t, session.client, response[:prefixSize])
				written := make(chan error, 1)
				go func() { written <- reliabilityWrite(session.origin, response[prefixSize:]) }()
				return transfer{session, response[prefixSize:], written}
			}
			slow := startResponse(slowSize)
			large := startResponse(largeSize)
			// Both responses have started. Keep their readers paused and their
			// response sides open until new connections complete an exchange.
			for i := 0; i < normalPerWave; i++ {
				session, response := open(normalSize)
				reliabilityCheck(t, reliabilityWriteFIN(session.origin, response))
				downloaded += reliabilityRead(t, session.client, response)
				reliabilityEOF(t, session.client)
				reliabilityAwait(t, session.done, "normal handler exit")
				completed++
			}
			for _, transfer := range []transfer{large, slow} {
				downloaded += reliabilityRead(t, transfer.session.client, transfer.rest)
				reliabilityCheck(t, reliabilityAwait(t, transfer.written, "origin writer exit"))
				reliabilityCheck(t, transfer.session.origin.CloseWrite())
				reliabilityEOF(t, transfer.session.client)
				reliabilityAwait(t, transfer.session.done, "mixed handler exit")
				completed++
			}
		})
		if t.Failed() {
			return
		}
	}
	wantConnections := waves * (2 + normalPerWave)
	wantUpload := wantConnections * requestSize
	wantDownload := waves * (slowSize + largeSize + normalPerWave*normalSize)
	if completed != wantConnections || uploaded != wantUpload || downloaded != wantDownload {
		t.Fatalf("completed/uploaded/downloaded = %d/%d/%d, want %d/%d/%d",
			completed, uploaded, downloaded, wantConnections, wantUpload, wantDownload)
	}
	t.Logf("%d waves, %d CONNECTs finished, %d upload bytes and %d download bytes verified in %s",
		waves, completed, uploaded, downloaded, time.Since(start))
}

func testSOCKSReliabilityBackpressure(t *testing.T) {
	fixture := newReliabilityFixture(t)
	path, retire := context.WithCancel(context.Background())
	defer retire()
	writing := &reliabilityWriteProbe{}
	upstream := NewServer(func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := fixture.dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		if err := conn.(*net.TCPConn).SetWriteBuffer(16 << 10); err != nil {
			conn.Close()
			return nil, err
		}
		writing.Conn = conn
		return writing, nil
	}, nil)
	type route struct {
		server  *Server
		life    context.Context
		observe func(bool, int64, time.Duration, time.Time)
	}
	var selected atomic.Pointer[route]
	selected.Store(&route{server: upstream, life: path})
	server := NewObservedBalancer(func(bool) (*Server, context.Context, func(bool, int64, time.Duration, time.Time)) {
		r := selected.Load()
		return r.server, r.life, r.observe
	})
	session := fixture.connect(t, server)
	reliabilityCheck(t, session.origin.SetReadBuffer(16<<10))
	reliabilityCheck(t, session.client.SetWriteBuffer(16<<10))
	// The origin deliberately doesn't read. Fill the TCP windows, then require
	// both a client-side timeout and a real upstream Write still in flight.
	reliabilityCheck(t, session.client.SetWriteDeadline(time.Now().Add(250*time.Millisecond)))
	payload := reliabilityPayload(12, 4<<20)
	n, err := session.client.Write(payload)
	var timeout net.Error
	if n <= 0 || n >= len(payload) || !errors.As(err, &timeout) || !timeout.Timeout() || !writing.active.Load() {
		t.Fatalf("relay never backed up: client wrote %d/%d bytes (%v), upstream write active=%v",
			n, len(payload), err, writing.active.Load())
	}

	retire()
	reliabilityAwait(t, session.done, "backpressured handler exit")
	if writing.active.Load() {
		t.Fatal("upstream write is still active after handler exit")
	}
	// A forced close can reset the client socket when upload data is unread.
	// An I/O deadline isn't closure, and neither peer should need to close first.
	var b [1]byte
	if count, err := session.client.Read(b[:]); count != 0 || (!errors.Is(err, io.EOF) && !errors.Is(err, syscall.ECONNRESET)) {
		t.Fatalf("client read after path cancellation = %d, %v; want EOF or reset", count, err)
	}
	received, err := io.ReadAll(io.LimitReader(session.origin, int64(n)+1))
	if err != nil || len(received) == 0 || len(received) > n || !bytes.Equal(received, payload[:len(received)]) {
		t.Fatalf("origin drained %d bytes after cancellation (%v), want a nonempty prefix of %d submitted bytes", len(received), err, n)
	}

	type observation struct {
		upload bool
		bytes  int64
	}
	var sampleMu sync.Mutex
	var samples []observation
	selected.Store(&route{
		server: NewServer(fixture.dial, nil),
		life:   t.Context(),
		observe: func(upload bool, n int64, _ time.Duration, _ time.Time) {
			sampleMu.Lock()
			defer sampleMu.Unlock()
			samples = append(samples, observation{upload, n})
		},
	})
	fresh := fixture.connect(t, server)
	request, response := []byte("new path upload"), []byte("new path download")
	reliabilityCheck(t, reliabilityWriteFIN(fresh.client, request))
	reliabilityRead(t, fresh.origin, request)
	reliabilityEOF(t, fresh.origin)
	reliabilityCheck(t, reliabilityWriteFIN(fresh.origin, response))
	reliabilityRead(t, fresh.client, response)
	reliabilityEOF(t, fresh.client)
	reliabilityAwait(t, fresh.done, "replacement handler exit")

	want := map[bool]int64{true: int64(len(request)), false: int64(len(response))}
	if len(samples) != len(want) {
		t.Fatalf("got %d observations, want one per direction: %+v", len(samples), samples)
	}
	for _, sample := range samples {
		if n, ok := want[sample.upload]; !ok || sample.bytes != n {
			t.Fatalf("unexpected observation: upload=%t bytes=%d; remaining=%v", sample.upload, sample.bytes, want)
		}
		delete(want, sample.upload)
	}
}

type reliabilityWriteProbe struct {
	// Keep the real socket but don't expose ReaderFrom, which bypasses Write.
	net.Conn
	active atomic.Bool
}

func (p *reliabilityWriteProbe) Write(b []byte) (int, error) {
	p.active.Store(true)
	defer p.active.Store(false)
	return p.Conn.Write(b)
}

func testSOCKSReliabilityNegotiation(t *testing.T) {
	listener := &reliabilityNegotiationListener{
		TCPListener: reliabilityListen(t),
		reading:     make(chan struct{}),
		readDone:    make(chan error, 1),
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	server := NewServer(nil, nil) // No greeting bytes are sent, so there is no upstream.
	go func() { served <- server.Serve(ctx, listener) }()
	client := reliabilityDial(t, listener.Addr().String())
	reliabilityAwait(t, listener.reading, "accepted greeting read")
	select {
	case err := <-listener.readDone:
		t.Fatalf("greeting read returned before cancellation: %v", err)
	default:
	}
	cancel()
	reliabilityEOF(t, client)
	if err := reliabilityAwait(t, listener.readDone, "blocked greeting read exit"); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("greeting read after cancellation = %v, want closed connection", err)
	}
	reliabilityCheck(t, reliabilityAwait(t, served, "Serve exit"))
}

type reliabilityNegotiationListener struct {
	*net.TCPListener
	reading  chan struct{}
	readDone chan error
}

func (l *reliabilityNegotiationListener) Accept() (net.Conn, error) {
	c, err := l.AcceptTCP()
	if err != nil {
		return nil, err
	}
	return &reliabilityNegotiationConn{Conn: c, listener: l}, nil
}

type reliabilityNegotiationConn struct {
	net.Conn
	listener *reliabilityNegotiationListener
}

func (c *reliabilityNegotiationConn) Read(b []byte) (int, error) {
	close(c.listener.reading)
	n, err := c.Conn.Read(b)
	c.listener.readDone <- err
	return n, err
}

type reliabilityFixture struct {
	proxy, origin *net.TCPListener
}

func newReliabilityFixture(t *testing.T) *reliabilityFixture {
	t.Helper()
	return &reliabilityFixture{proxy: reliabilityListen(t), origin: reliabilityListen(t)}
}

func (f *reliabilityFixture) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	if network != "tcp" || addr != f.origin.Addr().String() {
		return nil, fmt.Errorf("unexpected upstream %s %s", network, addr)
	}
	return (&net.Dialer{Timeout: reliabilityDeadline}).DialContext(ctx, "tcp4", addr)
}

type reliabilitySession struct {
	client, origin *net.TCPConn
	done           chan struct{}
}

func (f *reliabilityFixture) connect(t *testing.T, server *Server) *reliabilitySession {
	t.Helper()
	client := reliabilityDial(t, f.proxy.Addr().String())
	accepted := reliabilityAccept(t, f.proxy)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	t.Cleanup(func() {
		cancel()
		// In the failure path, close the accepted socket too so cleanup is bounded
		// even if production stops handling cancellation.
		_ = accepted.Close()
		reliabilityAwait(t, done, "session cleanup")
	})
	go func() {
		defer close(done)
		server.ServeConn(ctx, accepted)
	}()
	reliabilityCheck(t, handshake(client, cmdConnect, f.origin.Addr().String()))
	return &reliabilitySession{client, reliabilityAccept(t, f.origin), done}
}

func reliabilityListen(t *testing.T) *net.TCPListener {
	t.Helper()
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	reliabilityCheck(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

func reliabilityDial(t *testing.T, addr string) *net.TCPConn {
	t.Helper()
	c, err := net.DialTimeout("tcp4", addr, reliabilityDeadline)
	reliabilityCheck(t, err)
	return reliabilityBound(t, c.(*net.TCPConn))
}

func reliabilityAccept(t *testing.T, ln *net.TCPListener) *net.TCPConn {
	t.Helper()
	reliabilityCheck(t, ln.SetDeadline(time.Now().Add(reliabilityDeadline)))
	c, err := ln.AcceptTCP()
	reliabilityCheck(t, err)
	return reliabilityBound(t, c)
}

func reliabilityBound(t *testing.T, c *net.TCPConn) *net.TCPConn {
	t.Helper()
	t.Cleanup(func() { _ = c.Close() })
	reliabilityCheck(t, c.SetDeadline(time.Now().Add(reliabilityDeadline)))
	return c
}

func reliabilityAwait[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(reliabilityDeadline):
		t.Fatalf("timed out waiting for %s", what)
		var zero T
		return zero
	}
}

func reliabilityCheck(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func reliabilityWrite(c net.Conn, payload []byte) error {
	n, err := c.Write(payload)
	if err != nil {
		return fmt.Errorf("write %d/%d bytes: %w", n, len(payload), err)
	}
	if n != len(payload) {
		return io.ErrShortWrite
	}
	return nil
}

func reliabilityWriteFIN(c *net.TCPConn, payload []byte) error {
	if err := reliabilityWrite(c, payload); err != nil {
		return err
	}
	return c.CloseWrite()
}

func reliabilityRead(t *testing.T, r io.Reader, want []byte) int {
	t.Helper()
	got := make([]byte, len(want))
	n, err := io.ReadFull(r, got)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("payload read %d/%d bytes (%v), equal=%v", n, len(want), err, bytes.Equal(got, want))
	}
	return n
}

func reliabilityEOF(t *testing.T, r io.Reader) {
	t.Helper()
	var b [1]byte
	if n, err := r.Read(b[:]); n != 0 || err != io.EOF {
		t.Fatalf("read after payload = %d, %v, want EOF", n, err)
	}
}

func reliabilityPayload(seed, size int) []byte {
	p := make([]byte, size)
	for i := range p {
		p[i] = byte(i*31 + i/251 + seed*17)
	}
	return p
}
