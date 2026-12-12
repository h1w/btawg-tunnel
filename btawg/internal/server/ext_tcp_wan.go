package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"bittorrent-tunnel/btawg/internal/awg"
	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/socks"
)

func extTCPWANHashes(base, legacy string) (map[[20]byte]string, error) {
	hash, err := config.CarrierHash(base, legacy, config.ModeExtTCP)
	if err != nil {
		return nil, err
	}
	key, err := awg.InfoHashBytes(hash)
	if err != nil {
		return nil, err
	}
	hashes := map[[20]byte]string{key: config.CarrierFraming(config.ModeExtTCP)}
	if carrier.WANPriorityEnabled() {
		addExtTCPWANPriorityHashes(hashes, key)
	}
	return hashes, nil
}

func addExtTCPWANPriorityHashes(hashes map[[20]byte]string, key [20]byte) {
	for _, mode := range carrier.WANPriorityModes() {
		hashes[carrier.WANPriorityHash(key, mode)] = mode
	}
}

func (s *Server) openExtTCPWAN() error {
	if !s.wanTCPAddr.IsValid() {
		return nil
	}
	hashes, err := extTCPWANHashes(s.InfoHash(), s.cfg.LegacyTransport)
	if err != nil {
		return fmt.Errorf("Ext/TCP WAN discovery hash: %w", err)
	}
	lc := net.ListenConfig{Control: carrier.ExtTCPWANHubControl}
	listener, err := lc.Listen(context.Background(), "tcp4", s.wanTCPAddr.String())
	if err != nil {
		return fmt.Errorf("Ext/TCP WAN listener: %w", err)
	}
	s.wanTCPLn, s.wanTCPHashes = listener, hashes
	return nil
}

// Keep runtime failures of the optional listener out of the stock
// listeners' fatal error channel.
func (s *Server) serveExtTCPWAN(ctx context.Context) {
	ln := s.wanTCPLn
	defer ln.Close()
	stop := context.AfterFunc(ctx, func() { _ = ln.Close() })
	defer stop()
	for {
		c, err := socks.AcceptWithRetry(ctx, ln)
		if err != nil {
			select {
			case <-s.closed:
			default:
				if ctx.Err() == nil {
					slog.Error("Ext/TCP WAN listener stopped; restart the hub to recreate it",
						"listen", ln.Addr().String(), "err", err)
				}
			}
			return
		}
		if !s.startCarrierSession(ctx, c, "tcp", s.wanTCPHashes, true) {
			return
		}
	}
}
