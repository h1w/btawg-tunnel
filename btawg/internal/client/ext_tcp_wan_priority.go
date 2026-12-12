package client

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"syscall"
	"time"

	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/iptunnel"
	"bittorrent-tunnel/btawg/internal/tunsetup"
)

func dialCarrierTCP(ctx context.Context, addr netip.AddrPort, control func(string, string, syscall.RawConn) error) (net.Conn, error) {
	var guard tunsetup.UnderlayDialGuard
	dial := net.Dialer{Control: func(network, address string, raw syscall.RawConn) error {
		if err := guard.Control(network, address, raw); err != nil {
			return err
		}
		return control(network, address, raw)
	}}
	conn, err := dial.DialContext(ctx, "tcp", addr.String())
	if err != nil {
		return nil, fmt.Errorf("carrier dial %s: %w", addr, err)
	}
	conn, err = guard.Protect(conn, addr.Addr())
	if err != nil {
		return nil, fmt.Errorf("carrier underlay: %w", err)
	}
	return conn, nil
}

func (c *Client) carrierTCPControl() func(string, string, syscall.RawConn) error {
	if c.wanEndpoint.IsValid() {
		return carrier.ExtTCPWANClientControl
	}
	return carrier.TCPControl
}

func (c *Client) runWANPriority(ctx context.Context, addr netip.AddrPort, hash, peerID [20]byte, mode string, index int, priority *carrier.WANPriority) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-ctx.Done():
		case <-priority.Done():
			cancel()
		}
	}()
	for ctx.Err() == nil {
		records, local, err := c.dialWANPriority(ctx, addr, carrier.WANPriorityHash(hash, mode), peerID, priority.Key())
		if err == nil {
			if err = priority.AddLane(index, records); err == nil {
				fmt.Printf("btawg-client: Ext/TCP priority lane %d ready at %s\n", index, local)
				select {
				case <-records.Done():
				case <-ctx.Done():
				}
			} else {
				records.Wait()
			}
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (c *Client) dialWANPriority(ctx context.Context, addr netip.AddrPort, hash, peerID [20]byte, key [32]byte) (carrier.Transport, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, err := dialCarrierTCP(ctx, addr, c.carrierTCPControl())
	if err != nil {
		return nil, "", err
	}
	taken := false
	defer func() {
		if !taken {
			_ = conn.Close()
		}
	}()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, "", err
	}
	base, _, err := carrier.NewExtended(conn, hash, peerID)
	if err != nil {
		return nil, "", err
	}
	defer func() {
		if !taken {
			base.Wait()
		}
	}()
	identity, err := iptunnel.NewIdentity(c.cfg.ClientPrivKey, iptunnel.Client)
	if err != nil {
		return nil, "", err
	}
	cfg, err := identity.TLS(c.cfg.TLSServerKey)
	if err != nil {
		return nil, "", err
	}
	secure := tls.Client(iptunnel.Stream(conn, base), cfg)
	if err := secure.HandshakeContext(ctx); err != nil {
		return nil, "", err
	}
	if _, err := secure.Write(key[:]); err != nil {
		return nil, "", err
	}
	var ready [1]byte
	if _, err := io.ReadFull(secure, ready[:]); err != nil {
		return nil, "", err
	}
	if ready[0] != 1 {
		return nil, "", errors.New("Ext/TCP priority admission rejected")
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		return nil, "", err
	}
	if !stop() {
		return nil, "", ctx.Err()
	}
	records, err := iptunnel.SecureDatagramRecords(secure, base, "protected")
	if err != nil {
		return nil, "", err
	}
	taken = true
	return records, conn.LocalAddr().String(), nil
}
