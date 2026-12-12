package client

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"syscall"
	"testing"
	"time"

	"bittorrent-tunnel/btawg/internal/hubrelay"
)

func TestSOCKSRelayOnlyFallsBackOnConnectionRefused(t *testing.T) {
	dst := netip.MustParseAddrPort("1.1.1.1:80")
	gateway := netip.MustParseAddr("10.77.0.1")
	for _, mode := range []string{"native", "ext-tcp-wan"} {
		for _, status := range []string{"refused", "denied", "ready"} {
			t.Run(mode+"/"+status, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Second)
				defer cancel()
				direct := 0
				relay := func(_ context.Context, addr netip.AddrPort) (net.Conn, error) {
					if addr == dst {
						direct++
						a, b := net.Pipe()
						b.Close()
						return a, nil
					}
					if addr != netip.AddrPortFrom(gateway, hubrelay.Port) {
						return nil, fmt.Errorf("unexpected dial %s", addr)
					}
					if status == "refused" {
						return nil, syscall.ECONNREFUSED
					}
					a, b := net.Pipe()
					go func() {
						defer b.Close()
						got, err := hubrelay.Read(b)
						if err == nil && got == dst {
							reply := hubrelay.Denied
							if status == "ready" {
								reply = hubrelay.Ready
							}
							_ = hubrelay.Reply(b, reply)
							if status == "ready" {
								<-ctx.Done()
							}
						}
					}()
					return a, nil
				}
				c := &Client{wanSOCKS: relay}
				if mode == "native" {
					c.nativeSOCKS, c.wanSOCKS = relay, nil
				}
				conn, err := c.dialSOCKSData(ctx, gateway, dst)
				if conn != nil {
					conn.Close()
				}
				if status == "denied" && (err == nil || direct != 0) {
					t.Fatalf("relay denial: error=%v, direct=%d", err, direct)
				}
				if status == "refused" && (err != nil || direct != 1) {
					t.Fatalf("legacy hub fallback: error=%v, direct=%d", err, direct)
				}
				if status == "ready" && (err != nil || direct != 0 || conn == nil) {
					t.Fatalf("accepted relay: conn=%v, error=%v, direct=%d", conn, err, direct)
				}
			})
		}
	}
}
