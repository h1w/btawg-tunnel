package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/iptunnel"
)

func TestWindowsWANPriorityCarrier(t *testing.T) {
	const data = "Windows priority data"
	clientKey, hubKey := strings.Repeat("12", 32), strings.Repeat("34", 32)
	hub, err := iptunnel.NewIdentity(hubKey, iptunnel.Hub)
	if err != nil {
		t.Fatal(err)
	}
	clientPin, err := iptunnel.PublicKey(clientKey, iptunnel.Client)
	if err != nil {
		t.Fatal(err)
	}
	hubPin, err := iptunnel.PublicKey(hubKey, iptunnel.Hub)
	if err != nil {
		t.Fatal(err)
	}
	hubTLS, err := hub.TLS(clientPin)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	hash := carrier.WANPriorityHash([20]byte{1}, carrier.WANPriorityFirst)
	key := [32]byte{2}
	hubDone := make(chan error, 1)
	go func() { hubDone <- echoWindowsPriorityLane(ctx, ln, hubTLS, hash, key) }()
	c := Client{cfg: config.ClientConfig{ClientPrivKey: clientKey, TLSServerKey: hubPin}}
	lane, _, err := c.dialWANPriority(ctx, ln.Addr().(*net.TCPAddr).AddrPort(), hash, [20]byte{3}, key)
	if err != nil {
		t.Fatal(err)
	}
	defer lane.Wait()
	if err := lane.Send([]byte(data)); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-lane.Recv():
		if string(got) != data {
			t.Fatalf("Windows priority echo = %q", got)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case err := <-hubDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func echoWindowsPriorityLane(ctx context.Context, ln *net.TCPListener, cfg *tls.Config, hash [20]byte, key [32]byte) error {
	deadline, _ := ctx.Deadline()
	if err := ln.SetDeadline(deadline); err != nil {
		return err
	}
	conn, err := ln.AcceptTCP()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	base, _, _, err := carrier.AcceptHub(conn, [20]byte{4}, map[[20]byte]string{hash: carrier.WANPriorityFirst})
	if err != nil {
		return err
	}
	defer base.Wait()
	secure := tls.Server(iptunnel.Stream(conn, base), cfg)
	if err := secure.HandshakeContext(ctx); err != nil {
		return err
	}
	var got [32]byte
	if _, err := io.ReadFull(secure, got[:]); err != nil {
		return err
	}
	if got != key {
		return fmt.Errorf("unexpected Windows priority group key")
	}
	if _, err := secure.Write([]byte{1}); err != nil {
		return err
	}
	records, err := iptunnel.SecureDatagramRecords(secure, base, "protected")
	if err != nil {
		return err
	}
	defer records.Wait()
	select {
	case packet := <-records.Recv():
		return records.Send(packet)
	case <-ctx.Done():
		return ctx.Err()
	}
}
