package server

import (
	"context"
	"crypto/tls"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"bittorrent-tunnel/btawg/internal/awg"
	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/iptunnel"
	"bittorrent-tunnel/btawg/internal/store"
)

func TestStockExtTCPNegotiatesPriority(t *testing.T) {
	t.Setenv("BTAWG_EXT_TCP_WAN_LISTEN", "")
	t.Setenv("BTAWG_EXT_TCP_WAN_PRIORITY", "")
	t.Setenv("BTAWG_EXT_EXPERIMENT", "")
	cfg := config.DefaultServerConfig()
	cfg.Transport = config.ModeExtTCP
	cfg.ExternalIP = "127.0.0.1"
	cfg.CarrierPort, cfg.AWGPort, cfg.WGPort = freeTCPPort(t), freeUDPPort(t), freeUDPPort(t)
	st, err := store.Open(t.TempDir() + "/hub.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	priv, pub, err := awg.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	rec := store.ClientRecord{ID: "test", Name: "test", PrivKey: priv, PubKey: pub, IP: "10.77.0.2", PeerID: awg.PeerID(pub), Created: time.Now()}
	if err := st.CreateClient(rec); err != nil {
		t.Fatal(err)
	}
	s, err := New(cfg, st)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go s.Run(ctx)

	extHash, err := config.CarrierHash(s.InfoHash(), s.cfg.LegacyTransport, config.ModeExtTCP)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := awg.InfoHashBytes(extHash)
	if err != nil {
		t.Fatal(err)
	}
	peerID, err := awg.PeerIDBytes(rec.PeerID)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := iptunnel.NewIdentity(priv, iptunnel.Client)
	if err != nil {
		t.Fatal(err)
	}
	for _, offer := range []string{"", carrier.WANPriorityALPN} {
		name := "legacy-protected"
		if offer != "" {
			name = "priority"
		}
		t.Run(name, func(t *testing.T) {
			addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.CarrierPort))
			conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			deadline := time.Now().Add(5 * time.Second)
			if err := conn.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			base, _, err := carrier.NewHubExtended(conn, hash, peerID, true)
			if err != nil {
				t.Fatal(err)
			}
			defer base.Wait()
			tlsConfig, err := identity.TLS(s.TLSServerKey())
			if err != nil {
				t.Fatal(err)
			}
			if offer != "" {
				tlsConfig.NextProtos = []string{offer}
			}
			secure := tls.Client(iptunnel.Stream(conn, base), tlsConfig)
			if err := secure.Handshake(); err != nil {
				t.Fatal(err)
			}
			if got := secure.ConnectionState().NegotiatedProtocol; got != offer {
				t.Fatalf("negotiated protocol %q, want %q", got, offer)
			}
			modeKey := config.ModeExtTCP + "/" + rec.IP
			for time.Now().Before(deadline) {
				s.mu.Lock()
				session := s.modeCarriers[modeKey]
				s.mu.Unlock()
				if _, active := session.(*carrier.WANPriority); session != nil && active == (offer != "") {
					return
				}
				time.Sleep(10 * time.Millisecond)
			}
			t.Fatal("hub did not attach the negotiated carrier")
		})
	}
}

func TestExtTCPWANListenerRejectsOtherFraming(t *testing.T) {
	t.Setenv("BTAWG_EXT_TCP_WAN_PRIORITY", "")
	base := strings.Repeat("a", 40)
	hashes, err := extTCPWANHashes(base, config.ModeReqTCP)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range config.CarrierHelloModes() {
		h, err := config.CarrierHash(base, config.ModeReqTCP, mode)
		if err != nil {
			t.Fatal(err)
		}
		hash, err := awg.InfoHashBytes(h)
		if err != nil {
			t.Fatal(err)
		}
		if mode == config.ModeExtTCP {
			priority := carrier.WANPriorityModes()
			if hashes[hash] != "ext" || len(hashes) != 1+len(priority) {
				t.Fatalf("incorrect allowed hashes: %v", hashes)
			}
			for _, lane := range priority {
				if hashes[carrier.WANPriorityHash(hash, lane)] != lane {
					t.Fatalf("missing priority lane %q", lane)
				}
			}
			continue
		}
		t.Run(mode, func(t *testing.T) {
			client, hub := net.Pipe()
			defer client.Close()
			defer hub.Close()
			_ = client.SetDeadline(time.Now().Add(time.Second))
			_ = hub.SetDeadline(time.Now().Add(time.Second))
			done := make(chan error, 1)
			go func() {
				_, _, _, err := carrier.AcceptHub(hub, [20]byte{}, hashes)
				done <- err
			}()
			if _, err := client.Write(carrier.HandshakeBytes(hash, [20]byte{'p'})); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err == nil || !strings.Contains(err.Error(), "unknown infohash") {
				t.Fatalf("wrong framing rejection: %v", err)
			}
		})
	}
}
