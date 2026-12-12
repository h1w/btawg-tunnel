package server

import (
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun/netstack"

	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/store"
)

// A kernel hub forwards Internet traffic through the OS, but its admin
// endpoint belongs to the VPN. Accept it in an isolated stack on the
// default gateway, with no WAN socket and no changes to host firewall rules.
type panelVPN struct {
	addr netip.AddrPort
	mu   sync.RWMutex
	dev  tun.Device
	done chan struct{}
}

func (r *packetRouter) listenPanel(addr netip.AddrPort) (net.Listener, error) {
	dev, ns, err := netstack.CreateNetTUN([]netip.Addr{addr.Addr()}, nil, config.DefaultMTU)
	if err != nil {
		return nil, err
	}
	ln, err := ns.ListenTCPAddrPort(addr)
	if err != nil {
		dev.Close()
		return nil, err
	}
	p := &panelVPN{addr: addr, dev: dev, done: make(chan struct{})}
	go func() {
		defer close(p.done)
		r.dispatchFrom(dev)
	}()
	r.panel.Swap(p).close()
	return ln, nil
}

func (p *panelVPN) close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	dev := p.dev
	p.dev = nil
	p.mu.Unlock()
	dev.Close()
	<-p.done
}

// deliver runs only after the engine and live upload policy checked the source.
// Keep the reply on the originating transport without moving unrelated flows.
func (p *panelVPN) deliver(e *engineTun, packet []byte, now time.Time) bool {
	key, ok := flowKeyFromPacket(packet)
	if !ok || key.proto != 6 || key.dst != p.addr.Addr() || key.b != p.addr.Port() {
		return false
	}
	policy := e.router.policy
	policy.mu.RLock()
	allowed := policy.byIP[key.src].GroupID == store.DefaultGroupID
	policy.mu.RUnlock()
	if !allowed {
		return true
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.dev != nil {
		e.router.flows.pin(key.reverse(), e, now)
		_, _ = p.dev.Write([][]byte{packet}, 0)
	}
	return true
}
