package server

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"bittorrent-tunnel/btawg/internal/awg"
	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/store"
)

func TestExtTCPWANAcceptFailureKeepsStockListener(t *testing.T) {
	t.Setenv("BTAWG_EXT_TCP_WAN_LISTEN", "")
	cfg, st := extTCPWANTestHub(t)
	s, err := New(cfg, st)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	listener := &failingWANListener{closed: make(chan struct{})}
	s.wanTCPLn = listener

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	select {
	case err := <-done:
		t.Fatalf("optional accept error stopped stock hub: %v", err)
	case <-listener.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("terminal optional accept failure did not close the listener")
	}
	if listener.attempts != 2 {
		t.Fatalf("temporary error did not retry, attempts=%d", listener.attempts)
	}

	conn, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.CarrierPort)), time.Second)
	if err != nil {
		t.Fatalf("stock TCP is no longer reachable: %v", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	hash, err := config.CarrierHash(s.InfoHash(), s.cfg.LegacyTransport, config.ModeExtTCP)
	if err != nil {
		t.Fatal(err)
	}
	key, err := awg.InfoHashBytes(hash)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(carrier.HandshakeBytes(key, [20]byte{'p'})); err != nil {
		t.Fatal(err)
	}
	var response [68]byte
	if _, err := io.ReadFull(conn, response[:]); err != nil || !bytes.Equal(response[28:48], key[:]) {
		t.Fatalf("stock TCP no longer responds to carrier handshakes: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("hub returned an error on shutdown: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("hub did not stop on cancellation")
	}
}

func TestExtTCPWANOccupiedPortReleasesStockListeners(t *testing.T) {
	lc := net.ListenConfig{Control: carrier.ExtTCPWANHubControl}
	occupied, err := lc.Listen(t.Context(), "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Skipf("requires BBR and 4 MiB kernel send buffer cap: %v", err)
	}
	defer occupied.Close()
	t.Setenv("BTAWG_EXT_TCP_WAN_LISTEN", occupied.Addr().String())
	cfg, st := extTCPWANTestHub(t)
	s, err := New(cfg, st)
	if s != nil {
		s.Close()
	}
	if !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("occupied WAN port should fail startup with address in use, got %v", err)
	}

	addr := net.JoinHostPort("0.0.0.0", strconv.Itoa(cfg.CarrierPort))
	stockTCP, err := net.Listen("tcp4", addr)
	if err != nil {
		t.Fatalf("stock TCP listener leaked after startup failure: %v", err)
	}
	defer stockTCP.Close()
	stockUDP, err := net.ListenPacket("udp4", addr)
	if err != nil {
		t.Fatalf("stock UDP listener leaked after startup failure: %v", err)
	}
	defer stockUDP.Close()
}

func extTCPWANTestHub(t *testing.T) (config.ServerConfig, *store.Store) {
	t.Helper()
	cfg := config.DefaultServerConfig()
	cfg.ExternalIP = "127.0.0.1"
	tcp, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()
	cfg.CarrierPort = tcp.Addr().(*net.TCPAddr).Port
	for _, port := range []*int{&cfg.CarrierPort, &cfg.AWGPort, &cfg.WGPort} {
		if port != &cfg.CarrierPort {
			*port = 0
		}
		ln, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: *port})
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		*port = ln.LocalAddr().(*net.UDPAddr).Port
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return cfg, st
}

type temporaryWANAcceptError struct{}

func (temporaryWANAcceptError) Error() string   { return "temporary optional listener error" }
func (temporaryWANAcceptError) Temporary() bool { return true }
func (temporaryWANAcceptError) Timeout() bool   { return false }

type failingWANListener struct {
	attempts int
	closed   chan struct{}
	once     sync.Once
}

func (l *failingWANListener) Accept() (net.Conn, error) {
	l.attempts++
	if l.attempts == 1 {
		return nil, temporaryWANAcceptError{}
	}
	return nil, errors.New("terminal optional listener error")
}

func (l *failingWANListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (l *failingWANListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)} }
