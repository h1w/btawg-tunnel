package client

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"testing"

	"bittorrent-tunnel/btawg/internal/config"
)

func TestExtTCPWANKernelDiscoveryOverridesOnlyExtTCP(t *testing.T) {
	t.Setenv("BTAWG_EXT_TCP_WAN_ENDPOINT", "192.0.2.1:16882")
	for _, mode := range []string{config.ModeExtTCP, config.ModeExtUTP, config.ModeReqTCP} {
		c, err := newKernelClient(config.ClientConfig{
			Transport: mode, InfoHash: strings.Repeat("a", 40), CarrierEndpoint: "192.0.2.1:6881",
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := c.startDiscovery(); err != nil {
			t.Fatal(err)
		}
		addrs, err := c.disc(t.Context())
		want := "192.0.2.1:6881"
		if mode == config.ModeExtTCP {
			want = "192.0.2.1:16882"
		}
		if err != nil || len(addrs) != 1 || addrs[0].String() != want {
			t.Fatalf("%s discovery = %v, %v, want %s", mode, addrs, err, want)
		}
	}
}

func TestExtTCPWANSOCKSDialDoesNotReplaceOrdinaryOrNativeDial(t *testing.T) {
	ordinary := errors.New("ordinary")
	tuned := errors.New("tuned")
	native := errors.New("native")
	dial := func(err error) func(context.Context, netip.AddrPort) (net.Conn, error) {
		return func(context.Context, netip.AddrPort) (net.Conn, error) { return nil, err }
	}
	c := &Client{proxyTCP: dial(ordinary), wanSOCKS: dial(tuned)}
	gateway := netip.MustParseAddr("10.77.0.1")
	dst := netip.MustParseAddrPort("192.0.2.6:443")
	if _, err := c.dialSOCKSData(t.Context(), gateway, dst); err != tuned {
		t.Fatalf("SOCKS data did not use WAN dial: %v", err)
	}
	if _, err := c.proxyTCP(t.Context(), dst); err != ordinary {
		t.Fatalf("ordinary dial changed: %v", err)
	}
	c.nativeSOCKS = dial(native)
	if _, err := c.dialSOCKSData(t.Context(), gateway, dst); err != native {
		t.Fatalf("native SOCKS changed: %v", err)
	}
}
