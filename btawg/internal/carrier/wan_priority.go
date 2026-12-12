package carrier

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"net"
	"os"
	"sync"
)

const (
	WANPriorityFirst   = "ext-priority-first"
	WANPrioritySecond  = "ext-priority-second"
	maxPriorityPacket  = 256
	priorityQueueDepth = 64
)

const wanPriorityExporter = "btawg Ext/TCP priority group v1"

func WANPriorityEnabled() bool {
	return os.Getenv("BTAWG_EXT_TCP_WAN_PRIORITY") == "1"
}

func WANPriorityModes() [2]string {
	return [2]string{WANPriorityFirst, WANPrioritySecond}
}

func WANPriorityIndex(mode string) int {
	switch mode {
	case WANPriorityFirst:
		return 0
	case WANPrioritySecond:
		return 1
	default:
		return -1
	}
}

// WANPriorityHash distinguishes an auxiliary channel from a bulk connection
// before Ext framing and TLS authentication.
func WANPriorityHash(primary [20]byte, mode string) [20]byte {
	sha := sha256.New()
	sha.Write([]byte("btawg Ext/TCP channel v1: "))
	sha.Write([]byte(mode))
	sha.Write(primary[:])
	return [20]byte(sha.Sum(nil)[:20])
}

// WANPriorityKey ties authenticated auxiliary connections to one particular
// primary connection. A later connection for the same peer uses a new key.
func WANPriorityKey(secure *tls.Conn) ([32]byte, error) {
	state := secure.ConnectionState()
	key, err := state.ExportKeyingMaterial(wanPriorityExporter, nil, 32)
	if err != nil {
		return [32]byte{}, err
	}
	return [32]byte(key), nil
}

type priorityLane struct {
	transport Transport
	queue     chan []byte
	stop      chan struct{}
}

// WANPriority keeps the normal reliable bulk stream and merges received
// packets with two independent streams for short encrypted datagrams. Copies
// are suppressed by the authenticated AWG receive window.
type WANPriority struct {
	primary Transport
	key     [32]byte
	inbox   chan []byte
	done    chan struct{}
	mu      sync.Mutex
	closed  bool
	lanes   [2]*priorityLane
	readers sync.WaitGroup
}

func NewWANPriority(primary Transport, key [32]byte) *WANPriority {
	p := &WANPriority{primary: primary, key: key, inbox: make(chan []byte, receiveQueuePackets), done: make(chan struct{})}
	p.readers.Go(func() {
		p.forward(primary, nil)
		// Stop the auxiliary connections when the primary exits. Do not
		// wait for this reader from Close.
		p.Close()
	})
	return p
}

func (p *WANPriority) Key() [32]byte { return p.key }

func (p *WANPriority) AddLane(index int, transport Transport) error {
	if index < 0 || index >= len(p.lanes) {
		return errors.New("invalid Ext/TCP priority lane")
	}
	lane := &priorityLane{transport, make(chan []byte, priorityQueueDepth), make(chan struct{})}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return net.ErrClosed
	}
	if old := p.lanes[index]; old != nil {
		close(old.stop)
	}
	p.lanes[index] = lane
	p.readers.Go(func() {
		p.forward(transport, lane.stop)
		transport.Close()
	})
	p.readers.Go(func() {
		defer func() {
			transport.Wait()
			p.mu.Lock()
			if p.lanes[index] == lane {
				p.lanes[index] = nil
			}
			p.mu.Unlock()
		}()
		for {
			select {
			case <-lane.stop:
				return
			case <-p.done:
				return
			case <-transport.Done():
				return
			case packet := <-lane.queue:
				if transport.Send(packet) != nil {
					return
				}
			}
		}
	})
	return nil
}

func (p *WANPriority) forward(source Transport, stop <-chan struct{}) {
	for {
		select {
		case <-p.done:
			return
		case <-stop:
			return
		case <-source.Done():
			return
		case packet := <-source.Recv():
			select {
			case p.inbox <- packet:
			case <-p.done:
				return
			case <-stop:
				return
			case <-source.Done():
				return
			}
		}
	}
}

// Extra lanes receive only short datagrams. Data is copied before Send
// returns because the AWG engine owns the backing array.
func (p *WANPriority) queuePriority(packet []byte) bool {
	if len(packet) == 0 || len(packet) > maxPriorityPacket {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var copyOfPacket []byte
	enqueued := false
	for _, lane := range p.lanes {
		if lane == nil || len(lane.queue) == cap(lane.queue) {
			continue
		}
		select {
		case <-lane.transport.Done():
			continue
		default:
		}
		if copyOfPacket == nil {
			copyOfPacket = bytes.Clone(packet)
		}
		lane.queue <- copyOfPacket
		enqueued = true
	}
	return enqueued
}

func (p *WANPriority) Send(packet []byte) error {
	if p.queuePriority(packet) {
		return nil
	}
	return p.primary.Send(packet)
}

func (p *WANPriority) SendBatch(packets [][]byte) error {
	// Typical engine batches fit on stack. Use a slice so larger caller
	// batches preserve their original size on the primary.
	var scratch [32][]byte
	bulk := scratch[:0]
	for _, packet := range packets {
		if !p.queuePriority(packet) {
			bulk = append(bulk, packet)
		}
	}
	if len(bulk) == 0 {
		return nil
	}
	return sendBatch(p.primary, bulk)
}

func (p *WANPriority) Recv() <-chan []byte   { return p.inbox }
func (p *WANPriority) Done() <-chan struct{} { return p.done }

func (p *WANPriority) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	close(p.done)
	lanes := p.lanes
	p.mu.Unlock()
	p.primary.Close()
	for _, lane := range lanes {
		if lane != nil {
			lane.transport.Close()
		}
	}
}

func (p *WANPriority) Wait() {
	p.Close()
	p.primary.Wait()
	p.readers.Wait()
}
