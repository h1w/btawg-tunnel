package client

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"strconv"
	"testing"
	"time"

	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/checksum"
	"gvisor.dev/gvisor/pkg/tcpip/header"

	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/mesh"
)

func TestWindowsOverlayPortExcludesKernelWildcard(t *testing.T) {
	for _, tc := range []struct {
		name  string
		proto byte
	}{{"tcp", 6}, {"udp", 17}} {
		t.Run(tc.name, func(t *testing.T) {
			port, release, err := reserveOverlayPort(netip.MustParseAddr("127.0.0.1"), tc.proto)
			if err != nil {
				t.Fatal(err)
			}
			defer release()
			addr := net.JoinHostPort("0.0.0.0", strconv.Itoa(int(port)))
			if tc.proto == 6 {
				if ln, err := net.Listen("tcp4", addr); err == nil {
					ln.Close()
					t.Fatal("kernel listener acquired the overlay TCP source port")
				}
			} else if pc, err := net.ListenPacket("udp4", addr); err == nil {
				pc.Close()
				t.Fatal("kernel listener acquired the overlay UDP source port")
			}
		})
	}
}

func TestWindowsOverlayUDPReplySurvivesHubPathChange(t *testing.T) {
	local := netip.MustParseAddr("10.77.0.2")
	remote := netip.MustParseAddrPort("203.0.113.8:1053")
	s := &sharedTUN{mtu: 1280, ports: make(map[localPort]*socketPath), done: make(chan struct{})}
	s.pool.New = func() any { return newPacketBuffer(s.mtu) }
	a, b := s.newPath(), s.newPath()
	t.Cleanup(func() {
		a.Close()
		b.Close()
		for _, owner := range s.ports {
			owner.release()
		}
	})
	var ca, cb Client
	if err := a.proxySockets(&ca, local); err != nil {
		t.Fatal(err)
	}
	if err := b.proxySockets(&cb, local); err != nil {
		t.Fatal(err)
	}
	for i, c := range []*Client{&ca, &cb} {
		pc, err := c.proxyUDP(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer pc.Close()
		path, ingress := a, b
		if i == 1 {
			path, ingress = b, a
		}
		if _, err := pc.WriteTo([]byte{byte(i)}, net.UDPAddrFromAddrPort(remote)); err != nil {
			t.Fatal(err)
		}
		var port uint16
		select {
		case wire := <-path.packets:
			p := (*wire)[packetHeadroom:]
			port = binary.BigEndian.Uint16(p[20:22])
			s.pool.Put(wire)
		case <-time.After(time.Second):
			t.Fatal("UDP request went to the wrong transport")
		}
		p := testOverlayPacket(17, remote.Addr().As4(), local.As4(), remote.Port(), port)
		payload := []byte{byte(i), 0x55}
		p = append(p, payload...)
		p[8] = 64
		binary.BigEndian.PutUint16(p[2:4], uint16(len(p)))
		binary.BigEndian.PutUint16(p[24:26], uint16(len(p)-20))
		binary.BigEndian.PutUint16(p[10:12], ^header.IPv4(p).CalculateChecksum())
		if !ingress.deliverOverlay(p) {
			t.Fatal("proxy reply fell through to Wintun")
		}
		_ = pc.SetReadDeadline(time.Now().Add(time.Second))
		var got [8]byte
		n, from, err := pc.ReadFrom(got[:])
		if err != nil || !bytes.Equal(got[:n], payload) || from.String() != remote.String() {
			t.Fatalf("reply to owned overlay socket = %x from %v, %v", got[:n], from, err)
		}
	}
}

func TestWindowsSOCKSConnectRoutesTCPToPublicDestination(t *testing.T) {
	cfg := config.ClientConfig{
		Transport: config.ModeExtTCP,
		ClientIP:  "10.77.0.4",
		ServerIP:  "10.77.0.1",
		Subnet:    "10.77.0.0/24",
	}
	local := netip.MustParseAddr(cfg.ClientIP)
	target := netip.MustParseAddrPort("93.184.216.77:443")
	s := &sharedTUN{mtu: 1280, ports: make(map[localPort]*socketPath), done: make(chan struct{})}
	s.pool.New = func() any { return newPacketBuffer(s.mtu) }
	p := s.newPath()
	t.Cleanup(func() {
		p.Close()
		for _, owner := range s.ports {
			owner.release()
		}
	})
	c := &Client{cfg: cfg}
	if err := p.proxySockets(c, local); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	app, accepted := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.localProxy().ServeConn(ctx, accepted)
	}()
	t.Cleanup(func() {
		cancel()
		app.Close()
		<-done
	})
	deadline, _ := ctx.Deadline()
	if err := app.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Write([]byte{5, 1, 0}); err != nil {
		t.Fatal(err)
	}
	var greeting [2]byte
	if _, err := io.ReadFull(app, greeting[:]); err != nil || greeting != [2]byte{5, 0} {
		t.Fatalf("SOCKS greeting = %x, err = %v", greeting, err)
	}
	var request = [10]byte{5, 1, 0, 1}
	copy(request[4:8], target.Addr().AsSlice())
	binary.BigEndian.PutUint16(request[8:], target.Port())
	if _, err := app.Write(request[:]); err != nil {
		t.Fatal(err)
	}

	select {
	case wire := <-p.packets:
		packet := bytes.Clone((*wire)[packetHeadroom:])
		s.pool.Put(wire)
		ip := header.IPv4(packet)
		if len(ip) < 40 || ip.Protocol() != uint8(header.TCPProtocolNumber) ||
			ip.SourceAddress() != tcpip.AddrFrom4(local.As4()) ||
			ip.DestinationAddress() != tcpip.AddrFrom4(target.Addr().As4()) {
			t.Fatalf("first SOCKS TCP packet = %x, want %s -> %s", packet, local, target)
		}
		tcp := header.TCP(ip.Payload())
		if tcp.Flags()&header.TCPFlagSyn == 0 || tcp.DestinationPort() != target.Port() {
			t.Fatalf("first SOCKS TCP flags = %v, port = %d, want SYN to %s", tcp.Flags(), tcp.DestinationPort(), target)
		}
		const serverSeq = 1000
		synAck := overlayTCPPacket(target.Addr(), local, target.Port(), tcp.SourcePort(),
			serverSeq, tcp.SequenceNumber()+1, header.TCPFlagSyn|header.TCPFlagAck, nil)
		if !p.deliverOverlay(synAck) {
			t.Fatal("destination SYN-ACK did not reach its VPN socket")
		}

		var reply [10]byte
		if _, err := io.ReadFull(app, reply[:]); err != nil || reply[0] != 5 || reply[1] != 0 {
			t.Fatalf("SOCKS CONNECT reply = %x, err = %v", reply, err)
		}
		payload := []byte("response from the routed destination")
		response := overlayTCPPacket(target.Addr(), local, target.Port(), tcp.SourcePort(),
			serverSeq+1, tcp.SequenceNumber()+1, header.TCPFlagAck|header.TCPFlagPsh, payload)
		if !p.deliverOverlay(response) {
			t.Fatal("destination data did not reach its VPN socket")
		}
		got := make([]byte, len(payload))
		if _, err := io.ReadFull(app, got); err != nil || !bytes.Equal(got, payload) {
			t.Fatalf("SOCKS response = %q, err = %v", got, err)
		}
	case <-ctx.Done():
		t.Fatal("SOCKS CONNECT did not emit a TCP packet through the VPN")
	}
}

func overlayTCPPacket(src, dst netip.Addr, sport, dport uint16, seq, ack uint32, flags header.TCPFlags, payload []byte) []byte {
	p := make([]byte, 40+len(payload))
	p[0], p[9] = 0x45, 6
	binary.BigEndian.PutUint16(p[2:4], uint16(len(p)))
	p[8] = 64
	copy(p[12:16], src.AsSlice())
	copy(p[16:20], dst.AsSlice())
	tcp := p[20:]
	binary.BigEndian.PutUint16(tcp[0:2], sport)
	binary.BigEndian.PutUint16(tcp[2:4], dport)
	binary.BigEndian.PutUint32(tcp[4:8], seq)
	binary.BigEndian.PutUint32(tcp[8:12], ack)
	tcp[12] = 5 << 4
	tcp[13] = byte(flags)
	binary.BigEndian.PutUint16(tcp[14:16], 65535)
	copy(tcp[20:], payload)
	partial := header.PseudoHeaderChecksum(header.TCPProtocolNumber, tcpip.AddrFrom4(src.As4()), tcpip.AddrFrom4(dst.As4()), uint16(20+len(payload)))
	partial = checksum.Combine(partial, checksum.Checksum(payload, 0))
	sum := header.TCP(tcp).CalculateChecksum(partial)
	header.TCP(tcp).SetChecksum(^sum)
	binary.BigEndian.PutUint16(p[10:12], ^header.IPv4(p).CalculateChecksum())
	return p
}

type probeTestTUN struct {
	tun.Device
	writes int
}

func (d *probeTestTUN) Write(bufs [][]byte, _ int) (int, error) {
	d.writes += len(bufs)
	return len(bufs), nil
}

func TestWindowsDirectProbeNeverNeedsWintun(t *testing.T) {
	cfg := config.ClientConfig{ClientIP: "10.77.0.2", ServerIP: "10.77.0.1", Subnet: "10.77.0.0/24"}
	local, peer := netip.MustParseAddr(cfg.ClientIP), netip.MustParseAddr("10.77.0.3")
	dev := &probeTestTUN{}
	s := &sharedTUN{dev: dev, mtu: 1280, done: make(chan struct{})}
	s.pool.New = func() any { return newPacketBuffer(s.mtu) }
	s.enableDirect(cfg)
	s.applyPeerPolicies(compilePeerPolicies(PeerSettings{Incoming: []string{config.ModeExtUTP}}))
	p := s.newPath()
	fixture := directFlowPath(t, config.ModeExtUTP, false)
	p.directLife, p.directUntil, p.peerMode = fixture.directLife, fixture.directUntil, fixture.peerMode
	t.Cleanup(func() { p.Close() })
	link := &directTun{tunPath: p, local: local, peer: peer}
	probe := peerTCP(peer, local, 19600, mesh.PeerProbePort, 0x02)
	probe[8] = 64
	binary.BigEndian.PutUint16(probe[10:12], ^header.IPv4(probe).CalculateChecksum())
	peerIP, localIP := header.IPv4(probe).SourceAddress(), header.IPv4(probe).DestinationAddress()
	binary.BigEndian.PutUint16(probe[36:38], ^header.TCP(probe[20:]).CalculateChecksum(header.PseudoHeaderChecksum(header.TCPProtocolNumber, peerIP, localIP, 20)))
	if _, err := link.Write([][]byte{probe}, 0); err != nil {
		t.Fatal(err)
	}
	if dev.writes != 0 {
		t.Fatal("authenticated probe was sent to Windows Firewall through Wintun")
	}
	select {
	case buf := <-p.packets:
		reply := (*buf)[packetHeadroom:]
		defer s.pool.Put(buf)
		ip := header.IPv4(reply)
		tcp := header.TCP(reply[ip.HeaderLength():])
		if ip.SourceAddress() != localIP || ip.DestinationAddress() != peerIP || tcp.SourcePort() != mesh.PeerProbePort || tcp.DestinationPort() != 19600 || tcp.Flags() != header.TCPFlagSyn|header.TCPFlagAck {
			t.Fatalf("invalid direct probe reply: %x", reply)
		}
	case <-time.After(time.Second):
		t.Fatal("probe did not receive a SYN-ACK on its authenticated path")
	}
	if _, err := link.Write([][]byte{peerTCP(peer, local, 19601, 19722, 0x02)}, 0); err != nil || dev.writes != 1 {
		t.Fatalf("ordinary traffic did not reach Wintun: writes=%d err=%v", dev.writes, err)
	}
}
