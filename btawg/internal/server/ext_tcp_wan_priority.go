package server

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"io"
	"net"
	"time"

	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/iptunnel"
	"bittorrent-tunnel/btawg/internal/store"
)

func (s *Server) acceptExtTCPWANPriority(ctx context.Context, conn net.Conn, base carrier.Transport, peer store.ClientRecord, index int) {
	pin, err := iptunnel.PublicKey(peer.PrivKey, iptunnel.Client)
	if err != nil {
		return
	}
	cfg, err := s.tlsIdentity.TLS(pin)
	if err != nil {
		return
	}
	secure := tls.Server(iptunnel.Stream(conn, base), cfg)
	if err := secure.HandshakeContext(ctx); err != nil {
		return
	}
	var key [32]byte
	if _, err := io.ReadFull(secure, key[:]); err != nil {
		return
	}
	modeKey := config.ModeExtTCP + "/" + peer.IP
	s.mu.Lock()
	primary, _ := s.modeCarriers[modeKey].(*carrier.WANPriority)
	s.mu.Unlock()
	if !matchesWANPriority(primary, key) {
		_, _ = secure.Write([]byte{0})
		return
	}
	if _, err := secure.Write([]byte{1}); err != nil {
		return
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		return
	}
	records, err := iptunnel.SecureDatagramRecords(secure, base, "protected")
	if err != nil {
		return
	}
	defer records.Wait()
	if err := primary.AddLane(index, records); err != nil {
		return
	}
	select {
	case <-ctx.Done():
	case <-s.closed:
	case <-primary.Done():
	case <-records.Done():
	}
}

func matchesWANPriority(primary *carrier.WANPriority, key [32]byte) bool {
	if primary == nil {
		return false
	}
	expected := primary.Key()
	return subtle.ConstantTimeCompare(expected[:], key[:]) == 1
}
