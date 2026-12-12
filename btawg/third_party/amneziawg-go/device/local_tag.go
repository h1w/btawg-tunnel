/* SPDX-License-Identifier: MIT */

package device

import (
	"errors"

	"github.com/amnezia-vpn/amneziawg-go/v3/conn"
	"github.com/amnezia-vpn/amneziawg-go/v3/tun"
)

type localTUNReader struct {
	device tun.Device
	tagged tun.TaggedReader
	tags   []uint64
}

func newLocalTUNReader(device tun.Device, batchSize int) localTUNReader {
	reader := localTUNReader{device: device}
	if tagged, ok := device.(tun.TaggedReader); ok {
		reader.tagged = tagged
		reader.tags = make([]uint64, batchSize)
	}
	return reader
}

func (r *localTUNReader) read(bufs [][]byte, sizes []int, offset int) (int, error) {
	if r.tagged == nil {
		return r.device.Read(bufs, sizes, offset)
	}
	clear(r.tags)
	return r.tagged.ReadTagged(bufs, sizes, r.tags, offset)
}

func (r *localTUNReader) tag(i int) uint64 {
	if r.tags == nil {
		return 0
	}
	return r.tags[i]
}

// Keep the byte-only path free of tag storage until a nonzero tag survives.
type localSendBatch struct {
	bufs [][]byte
	tags []uint64
}

func (b *localSendBatch) reset() {
	b.bufs = b.bufs[:0]
	b.tags = b.tags[:0]
}

// appendSealed also reports whether an ordinary data packet was appended.
func (b *localSendBatch) appendSealed(elem *QueueOutboundElement) bool {
	if elem.packet == nil { // encryption failed
		return false
	}
	tag := elem.localTag
	if elem.isKeepalive {
		tag = 0
	}
	if tag != 0 && len(b.tags) == 0 {
		// Backfill the preceding untagged members of this compacted batch.
		b.tags = append(b.tags, make([]uint64, len(b.bufs))...)
	}
	if tag != 0 || len(b.tags) != 0 {
		b.tags = append(b.tags, tag)
	}
	b.bufs = append(b.bufs, elem.packet)
	return !elem.isKeepalive
}

var (
	errLocalTagCount       = errors.New("AWG local tag count does not match sealed datagrams")
	errLocalTagUnsupported = errors.New("AWG bind does not accept local tags")
)

func sendWithLocalTags(b conn.Bind, bufs [][]byte, tags []uint64, ep conn.Endpoint) error {
	if len(tags) == 0 {
		return b.Send(bufs, ep)
	}
	if len(tags) != len(bufs) {
		return errLocalTagCount
	}
	tagged, ok := b.(conn.TaggedSender)
	if !ok {
		return errLocalTagUnsupported
	}
	return tagged.SendTagged(bufs, tags, ep)
}
