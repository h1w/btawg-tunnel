package server

import (
	"net/netip"
	"testing"
	"time"

	"bittorrent-tunnel/btawg/internal/config"
)

func TestBurstAdmissionCandidateIsExtTCPOnly(t *testing.T) {
	r := &packetRouter{engines: make(map[string]*engineTun)}
	extTCP := r.newEngine(netip.Addr{})
	extUDP := r.newEngine(netip.Addr{})
	r.engines[config.ModeExtTCP] = extTCP
	r.engines[config.ModeExtUTP] = extUDP

	if !r.shouldAdmitBurst(extTCP, netip.MustParseAddr("10.77.0.2"), time.Now()) {
		t.Fatal("Ext/TCP overflow should receive the bounded admission opportunity")
	}
	for name, engine := range map[string]*engineTun{"Ext/UDP": extUDP, "unrelated": r.newEngine(netip.Addr{}), "TLS": r.newEngine(netip.MustParseAddr("10.77.0.3"))} {
		if r.shouldAdmitBurst(engine, netip.MustParseAddr("10.77.0.2"), time.Now()) {
			t.Errorf("%s received the Ext/TCP-only admission opportunity", name)
		}
	}
}

func TestAdmitBurstUntilDeadlineOrShutdown(t *testing.T) {
	r := &packetRouter{closed: make(chan struct{})}
	e := &engineTun{router: r, packets: make(chan *routerPacket), closed: make(chan struct{})}
	pkt := new(routerPacket)
	expired := make(chan time.Time)
	close(expired)
	if accepted, full := e.admitBurst(pkt, expired); accepted || !full {
		t.Fatal("a stalled engine must release the shared dispatcher at the batch deadline")
	}
	result := make(chan bool, 1)
	go func() { got, full := e.admitBurst(pkt, nil); result <- got && !full }()
	select {
	case got := <-e.packets:
		if got != pkt {
			t.Fatal("different packet admitted")
		}
	case <-time.After(time.Second):
		t.Fatal("temporary pressure dropped an original before the reader could take it")
	}
	if !<-result {
		t.Fatal("admitted original was counted as dropped")
	}
	close(r.closed)
	if got, full := e.admitBurst(pkt, nil); got || full {
		t.Fatal("shutdown should release blocked admission without counting congestion")
	}
}
