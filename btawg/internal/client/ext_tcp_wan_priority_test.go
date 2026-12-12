package client

import (
	"context"
	"crypto/tls"
	"net"
	"strings"
	"testing"
	"time"

	"bittorrent-tunnel/btawg/internal/carrier"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/iptunnel"
)

func TestOverlayExtTCPWANPriorityNegotiation(t *testing.T) {
	t.Setenv("BTAWG_EXT_TCP_WAN_PRIORITY", "")
	t.Setenv("BTAWG_EXT_EXPERIMENT", "")
	clientKey := strings.Repeat("12", 32)
	clientPin, err := iptunnel.PublicKey(clientKey, iptunnel.Client)
	if err != nil {
		t.Fatal(err)
	}
	hub, err := iptunnel.NewIdentity(strings.Repeat("34", 32), iptunnel.Hub)
	if err != nil {
		t.Fatal(err)
	}
	c := Client{cfg: config.ClientConfig{
		Transport: config.ModeExtTCP, ClientPrivKey: clientKey, TLSServerKey: hub.Pin(),
	}}
	for _, protocol := range []string{"", carrier.WANPriorityALPN} {
		name := "legacy"
		if protocol != "" {
			name = "priority"
		}
		t.Run(name, func(t *testing.T) {
			cfg, err := hub.TLS(clientPin)
			if err != nil {
				t.Fatal(err)
			}
			if protocol != "" {
				cfg.NextProtos = []string{protocol}
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			local, remote := net.Pipe()
			defer local.Close()
			defer remote.Close()
			deadline, _ := ctx.Deadline()
			_ = local.SetDeadline(deadline)
			_ = remote.SetDeadline(deadline)
			hash := [20]byte{1}
			hubResult := make(chan error, 1)
			go func() {
				base, _, _, err := carrier.AcceptHub(remote, [20]byte{2}, map[[20]byte]string{hash: "ext"})
				if err != nil {
					hubResult <- err
					return
				}
				defer base.Wait()
				hubResult <- tls.Server(iptunnel.Stream(remote, base), cfg).HandshakeContext(ctx)
				<-ctx.Done()
			}()
			base, _, err := carrier.NewHubExtended(local, hash, [20]byte{3}, true)
			if err != nil {
				t.Fatal(err)
			}
			defer base.Wait()
			records, key, err := c.protectCarrier(ctx, local, base, carrier.ExtendedExperiment(base))
			if err != nil {
				t.Fatal(err)
			}
			defer records.Wait()
			if err := <-hubResult; err != nil {
				t.Fatal(err)
			}
			if enabled := key != ([32]byte{}); enabled != (protocol != "") {
				t.Fatalf("priority enabled = %t with hub protocol %q", enabled, protocol)
			}
		})
	}
}
