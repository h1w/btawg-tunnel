package awgrepair

import (
	"encoding/binary"
	"hash/maphash"
	"net/netip"
)

const (
	priorityIPLimit   = 256
	priorityFlowSlots = 4096
)

type priorityClassifier struct {
	seed maphash.Seed
	bulk [priorityFlowSlots]ackFlow
}

func newPriorityClassifier() *priorityClassifier {
	return &priorityClassifier{seed: maphash.MakeSeed()}
}

// SetWANPriority installs the carrier lookup before this TUN enters service.
func (d *Device) SetWANPriority(active func(netip.Addr) bool) {
	d.wanPriority = active
	d.priorityClass = newPriorityClassifier()
}

// ReadTagged is an optional local AWG reader. Classify before the encrypted
// length is randomized. A tag never enters the packet or the wire format.
func (d *Device) ReadTagged(bufs [][]byte, sizes []int, tags []uint64, offset int) (int, error) {
	n, err := d.Read(bufs, sizes, offset)
	if d.wanPriority == nil || offset < 0 {
		return n, err
	}
	for i := range min(n, len(tags)) {
		length := sizes[i]
		if length > 0 && length <= len(bufs[i])-offset && d.priorityClass.interactiveIP(bufs[i][offset:offset+length]) {
			tags[i] = 1
		}
	}
	return n, err
}

func (c *priorityClassifier) interactiveIP(packet []byte) bool {
	if len(packet) < 20 || packet[0]>>4 != 4 ||
		int(binary.BigEndian.Uint16(packet[2:4])) != len(packet) ||
		binary.BigEndian.Uint16(packet[6:8])&0x3fff != 0 {
		return false
	}
	header := int(packet[0]&15) * 4
	if header < 20 || header > len(packet) {
		return false
	}
	data := packet[header:]
	switch packet[9] {
	case 1, 17: // ICMP and short UDP.
		return len(packet) <= priorityIPLimit && len(data) >= 8
	case 6:
		key, tcp, end, ok := parseFlightPacket(packet)
		if !ok {
			return false
		}
		slot := &c.bulk[maphash.Comparable(c.seed, key)%priorityFlowSlots]
		// Once a connection carries full-sized data, keep its short tail
		// and FIN behind its other bytes on the primary TCP connection.
		if tcp[13]&2 != 0 && *slot == key {
			*slot = ackFlow{}
		}
		if len(packet) > priorityIPLimit {
			if end < len(tcp) {
				*slot = key
			}
			return false
		}
		return *slot != key && (end < len(tcp) || tcp[13]&7 != 0)

	default:
		return false
	}
}
