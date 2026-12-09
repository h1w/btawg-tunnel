package carrier

import (
	"bytes"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

// signalingWriter records each write on a channel so a test can observe the
// exact flush boundaries SendBatch chooses.
type signalingWriter struct {
	net.Conn
	writes chan []byte
}

func (w *signalingWriter) Write(b []byte) (int, error) {
	w.writes <- bytes.Clone(b)
	return len(b), nil
}

func nextWrite(t *testing.T, writes <-chan []byte) []byte {
	t.Helper()
	select {
	case b := <-writes:
		return b
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for write")
		return nil
	}
}

func readPieceMessage(t *testing.T, r *bytes.Reader) (msgID byte, index, off uint32, size int, continued bool, data []byte) {
	t.Helper()
	msg := readMessage(t, r)
	if len(msg) < 11 {
		t.Fatalf("piece message too short: %d", len(msg))
	}
	lengthField := binary.BigEndian.Uint16(msg[9:])
	return msg[0], binary.BigEndian.Uint32(msg[1:]), binary.BigEndian.Uint32(msg[5:]),
		int(lengthField &^ pieceContinuation), lengthField&pieceContinuation != 0, msg[11:]
}

// SendBatch must split a payload larger than one wire block across credits and
// mark every frame but the last as a continuation, even on the baseline path.
func TestRequestPieceCompactBatchSplitsOversizedPacket(t *testing.T) {
	w := &signalingWriter{writes: make(chan []byte, 4)}
	x := newRequestPieceCarrier(w, wideRequestFeature|compactRequestFeature, wideRequestFeature|compactRequestFeature)
	x.requests <- 1
	x.requests <- 3

	p := bytes.Repeat([]byte{0x5a}, BlockSize-2)
	if err := x.SendBatch([][]byte{p}); err != nil {
		t.Fatal(err)
	}

	r := bytes.NewReader(nextWrite(t, w.writes))
	id, idx, off, size, continued, data := readPieceMessage(t, r)
	if id != 7 || idx != 1 || off != 0 || size != compactBlockSize-2 || !continued || !bytes.Equal(data[:size], p[:size]) {
		t.Fatalf("first frame id=%d idx=%d off=%d size=%d continued=%t", id, idx, off, size, continued)
	}
	id, idx, off, size, continued, data = readPieceMessage(t, r)
	if id != 7 || idx != 3 || off != 0 || size != len(p)-(compactBlockSize-2) || continued || !bytes.Equal(data[:size], p[compactBlockSize-2:]) {
		t.Fatalf("second frame id=%d idx=%d off=%d size=%d continued=%t", id, idx, off, size, continued)
	}
	if r.Len() != 0 || len(w.writes) != 0 || len(x.requests) != 0 {
		t.Fatal("unexpected trailing frames or credits")
	}
}

// A datagram that spans more credits than are ready at once must be flushed as
// a continuation and resumed by the next credit without losing its boundary.
func TestRequestPieceVariedBatchContinuesAcrossFlushes(t *testing.T) {
	w := &signalingWriter{writes: make(chan []byte, 4)}
	x := newRequestPieceCarrier(w, autoVariedRequestFeature, autoVariedRequestFeature)

	p := bytes.Repeat([]byte{0x33}, 1800)
	x.inBegin[1], x.inLen[1] = 5, 800
	x.requests <- 1
	done := make(chan error, 1)
	go func() { done <- x.SendBatch([][]byte{p}) }()

	r := bytes.NewReader(nextWrite(t, w.writes))
	if _, idx, off, size, continued, data := readPieceMessage(t, r); idx != 1 || off != 5 || size != 798 || !continued || !bytes.Equal(data[:size], p[:size]) {
		t.Fatalf("first flush idx=%d off=%d size=%d continued=%t", idx, off, size, continued)
	}
	// The continuation must already be on the wire while no replacement
	// credit exists; SendBatch is parked waiting for the next one.
	select {
	case err := <-done:
		t.Fatalf("SendBatch returned before a replacement credit: %v", err)
	default:
	}

	x.inBegin[3], x.inLen[3] = 7, 700
	x.requests <- 3
	r = bytes.NewReader(nextWrite(t, w.writes))
	if _, idx, off, size, continued, data := readPieceMessage(t, r); idx != 3 || off != 7 || size != 698 || !continued || !bytes.Equal(data[:size], p[798:798+size]) {
		t.Fatalf("second flush idx=%d off=%d size=%d continued=%t", idx, off, size, continued)
	}

	x.inBegin[5], x.inLen[5] = 9, BlockSize
	x.requests <- 5
	r = bytes.NewReader(nextWrite(t, w.writes))
	if _, idx, off, size, continued, data := readPieceMessage(t, r); idx != 5 || off != 9 || size != 304 || continued || !bytes.Equal(data[:size], p[1496:]) {
		t.Fatalf("third flush idx=%d off=%d size=%d continued=%t", idx, off, size, continued)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SendBatch did not finish")
	}
}

// A varied credit without a recorded request length is a protocol invariant
// violation; encoding it must return an error instead of panicking.
func TestRequestPieceVariedMissingCreditLengthFails(t *testing.T) {
	w := &signalingWriter{writes: make(chan []byte, 1)}
	x := newRequestPieceCarrier(w, autoVariedRequestFeature, autoVariedRequestFeature)
	x.requests <- 1
	if err := x.Send([]byte{1, 2, 3}); err == nil {
		t.Fatal("expected an error for a credit without a request length")
	}
	select {
	case b := <-w.writes:
		t.Fatalf("wrote %v despite the invalid credit", b)
	default:
	}
}

// A keepalive is a bare wire write, so it must not interleave with a frame
// that another writer is composing.
func TestSendKeepaliveWaitsForWriter(t *testing.T) {
	w := &signalingWriter{writes: make(chan []byte, 1)}
	x := &extCarrier{c: w}
	x.writeMu.Lock()
	done := make(chan error, 1)
	go func() { done <- SendKeepalive(x) }()

	select {
	case b := <-w.writes:
		t.Fatalf("keepalive wrote %v while the writer was locked", b)
	case <-time.After(50 * time.Millisecond):
	}
	x.writeMu.Unlock()

	select {
	case b := <-w.writes:
		if !bytes.Equal(b, []byte{0, 0, 0, 0}) {
			t.Fatalf("keepalive = %v", b)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("keepalive did not write after unlock")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SendKeepalive did not return")
	}
}
