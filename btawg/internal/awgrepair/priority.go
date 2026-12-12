package awgrepair

import (
	"encoding/binary"
	"net/netip"
)

const priorityIPLimit = 256

// SetWANPriority installs the carrier lookup before this TUN enters service.
func (d *Device) SetWANPriority(active func(netip.Addr) bool) {
	d.wanPriority = active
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
		if length > 0 && length <= len(bufs[i])-offset && interactiveIP(bufs[i][offset:offset+length]) {
			tags[i] = 1
		}
	}
	return n, err
}

func interactiveIP(packet []byte) bool {
	if len(packet) < 20 || len(packet) > priorityIPLimit || packet[0]>>4 != 4 ||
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
		return len(data) >= 8
	case 6:
		if len(data) < 20 {
			return false
		}
		end := int(data[12]>>4) * 4
		if end < 20 || end > len(data) {
			return false
		}
		// ACK-only trains from bulk TCP can themselves congest the
		// auxiliary streams. TCP data and connection control qualify.
		return end < len(data) || data[13]&7 != 0
	default:
		return false
	}
}
