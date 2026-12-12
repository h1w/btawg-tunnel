package e2e

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/netip"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"bittorrent-tunnel/btawg/internal/client"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/panel"
	"bittorrent-tunnel/btawg/internal/socks"
)

func TestPanelThroughVPN(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	relay := newRelay(t)
	hub, st, recs := hubWithClients(t, ctx, relay, []clientSpec{{id: "panel-client", ip: "10.77.0.2", noInternet: true, visiblePeers: []string{}}}, config.ModeExtTCP)
	const addr = "10.77.0.1:8080"
	ap := netip.MustParseAddrPort(addr)
	// Use only the VPN stack so tests do not depend on host port 8080.
	ln, err := hub.OverlayNet().ListenTCPAddrPort(ap)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	web := &http.Server{Handler: panel.New(st, hub, "admin", string(hash)).Handler()}
	go func() { _ = web.Serve(ln) }()
	defer web.Close()
	c, err := client.New(clientConfigFor(hub, recs[0], relay, "10.77.0.2"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	go c.Run(ctx)
	proxy := socks.NewClient(waitSocksAddr(t, c))
	waitConnected(t, hub, "10.77.0.2")
	for _, tc := range []struct {
		name string
		dial func(context.Context, string, string) (net.Conn, error)
	}{
		{"direct", func(ctx context.Context, _, _ string) (net.Conn, error) { return c.OverlayDialTCP(ctx, ap) }},
		{"SOCKS5", proxy.Dial},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jar, err := cookiejar.New(nil)
			if err != nil {
				t.Fatal(err)
			}
			hc := http.Client{Jar: jar, Timeout: 8 * time.Second, Transport: &http.Transport{DialContext: tc.dial, DisableKeepAlives: true}}
			resp, err := hc.Get("http://" + addr + "/")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil || resp.StatusCode != 200 || resp.Request.URL.Path != "/login" || !strings.Contains(string(body), "password") {
				t.Fatalf("expected login page, got %s %d: %v", resp.Request.URL.Path, resp.StatusCode, err)
			}
			loggedIn, err := hc.PostForm("http://"+addr+"/login", map[string][]string{"username": {"admin"}, "password": {"test-password"}})
			if err != nil {
				t.Fatal(err)
			}
			defer loggedIn.Body.Close()
			dashboard, err := io.ReadAll(loggedIn.Body)
			if err != nil || loggedIn.StatusCode != 200 || loggedIn.Request.URL.Path != "/" || !strings.Contains(string(dashboard), "panel-client") {
				t.Fatalf("dashboard unavailable after login: %d %v", loggedIn.StatusCode, err)
			}
		})
	}
	// A different live gateway service must still be rejected by SOCKS.
	other, err := hub.OverlayNet().ListenTCPAddrPort(netip.MustParseAddrPort("10.77.0.1:8081"))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if conn, err := proxy.Dial(ctx, "tcp", other.Addr().String()); err == nil {
		conn.Close()
		t.Fatal("SOCKS permitted an unrelated gateway port")
	}
}
