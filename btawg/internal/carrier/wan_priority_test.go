package carrier

import (
	"bytes"
	"net"
	"testing"
	"time"
)

func TestWANPriorityDistributesShortDatagramsAndFallsBack(t *testing.T) {
	makePair := func() (Transport, Transport) {
		return pair(t,
			func(c net.Conn) (Transport, [20]byte, error) { return NewExtended(c, testHash, peerA) },
			func(c net.Conn) (Transport, [20]byte, error) { return NewExtended(c, testHash, peerB) },
		)
	}
	primary, bulkPeer := makePair()
	a, firstPeer := makePair()
	b, secondPeer := makePair()
	p := NewWANPriority(primary, [32]byte{42})
	t.Cleanup(p.Wait)
	if err := p.AddLane(0, a); err != nil {
		t.Fatal(err)
	}
	if err := p.AddLane(1, b); err != nil {
		t.Fatal(err)
	}

	receive := func(source <-chan []byte, want []byte) {
		t.Helper()
		select {
		case got := <-source:
			if !bytes.Equal(got, want) {
				t.Fatalf("got %x, want %x", got, want)
			}
		case <-time.After(time.Second):
			t.Fatal("datagram was not delivered")
		}
	}

	short := []byte{4, 5, 6}
	wantShort := bytes.Clone(short)
	bulk := bytes.Repeat([]byte{7}, 1400)
	if err := p.SendTagged([][]byte{bulk, short}, []uint64{0, 1}); err != nil {
		t.Fatal(err)
	}
	short[0] = 0xff
	receive(firstPeer.Recv(), wantShort)
	receive(secondPeer.Recv(), wantShort)
	receive(bulkPeer.Recv(), bulk)
	if err := secondPeer.Send(wantShort); err != nil {
		t.Fatal(err)
	}
	receive(p.Recv(), wantShort)

	a.Close()
	b.Close()
	if err := p.SendTagged([][]byte{wantShort}, []uint64{1}); err != nil {
		t.Fatal(err)
	}
	receive(bulkPeer.Recv(), wantShort)
	p.Wait()
	select {
	case <-p.Done():
	default:
		t.Fatal("priority transport survived Wait")
	}
}
