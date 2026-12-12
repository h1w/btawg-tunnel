package server

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"testing"
	"time"

	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun/netstack"

	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/store"
)

// The host stack has no panel socket. Route a client stack through one
// authenticated engine and verify the reply returns on that same engine.
func TestPanelKernelVPN(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/panel.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	src := netip.MustParseAddr("10.77.0.1")
	gw := netip.MustParseAddr("10.77.0.6")
	if err := st.SaveGroup(store.GroupRecord{ID: store.DefaultGroupID, Name: "Default", Subnet: "10.77.0.0/24", ServerIP: gw.String()}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateClient(store.ClientRecord{ID: "a", IP: src.String(), GroupID: store.DefaultGroupID, PubKey: "a", PeerID: "a", NoInternet: true}); err != nil {
		t.Fatal(err)
	}
	policy := newPolicySnapshot()
	if err := policy.reload(st, gw); err != nil {
		t.Fatal(err)
	}
	inner, _, err := netstack.CreateNetTUN([]netip.Addr{gw}, nil, config.DefaultMTU)
	if err != nil {
		t.Fatal(err)
	}
	r := newPacketRouter(inner, true, policy)
	defer r.close()
	s := &Server{st: st, router: r, policy: policy, closed: make(chan struct{})}
	web := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) { fmt.Fprint(w, "admin") })}
	defer web.Close()
	errs, err := s.StartPanel(t.Context(), 0, web)
	if err != nil {
		t.Fatal(err)
	}
	defer s.closePanel()
	dev, ns, err := netstack.CreateNetTUN([]netip.Addr{src}, nil, config.DefaultMTU)
	if err != nil {
		t.Fatal(err)
	}
	defer dev.Close()
	pipe := func(in, out tun.Device) {
		bufs := [][]byte{make([]byte, routerBufSize)}
		sizes := make([]int, 1)
		for {
			n, err := in.Read(bufs, sizes, 0)
			if err != nil {
				return
			}
			if n == 1 {
				if _, err := out.Write([][]byte{bufs[0][:sizes[0]]}, 0); err != nil {
					return
				}
			}
		}
	}
	go pipe(dev, r.wg)
	go pipe(r.wg, dev)
	hc := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
		return ns.DialContextTCPAddrPort(ctx, netip.MustParseAddrPort(addr))
	}}}
	check := func() {
		t.Helper()
		res, err := hc.Get("http://" + s.panel.addr.String())
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil || string(b) != "admin" {
			t.Fatal(string(b), err)
		}
	}
	check()
	gw = netip.MustParseAddr("10.77.0.7")
	if err := st.SaveGroup(store.GroupRecord{ID: store.DefaultGroupID, Name: "Default", Subnet: "10.77.0.0/24", ServerIP: gw.String()}); err != nil {
		t.Fatal(err)
	}
	if err := policy.reload(st, gw); err != nil {
		t.Fatal(err)
	}
	s.applyMu.Lock()
	err = s.rebindPanel(gw)
	s.applyMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	check()
	select {
	case err := <-errs:
		t.Fatal(err)
	default:
	}
}
