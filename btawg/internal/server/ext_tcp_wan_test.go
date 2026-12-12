package server

import (
	"net"
	"strings"
	"testing"
	"time"

	"bittorrent-tunnel/btawg/internal/awg"
	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/config"
)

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
