package awgrepair

import (
	"encoding/binary"
	"testing"
)

func TestInteractiveWANClassification(t *testing.T) {
	packet := func(protocol byte, transportBytes int) []byte {
		data := make([]byte, 20+transportBytes)
		data[0], data[9] = 0x45, protocol
		binary.BigEndian.PutUint16(data[2:4], uint16(len(data)))
		if protocol == 6 {
			binary.BigEndian.PutUint16(data[20:22], 1234)
			data[32], data[33] = 5<<4, 16
		}
		return data
	}
	interactiveIP := newPriorityClassifier().interactiveIP
	if !interactiveIP(packet(1, 64)) || !interactiveIP(packet(17, 40)) {
		t.Fatal("short ICMP and UDP should be eligible")
	}
	if !interactiveIP(packet(6, 52)) || interactiveIP(packet(6, 20)) || interactiveIP(packet(6, 1280)) {
		t.Fatal("only short TCP data should be eligible")
	}
	fin := packet(6, 20)
	fin[33] |= 1
	if interactiveIP(fin) || interactiveIP(packet(6, 48)) {
		t.Fatal("bulk tail and FIN must stay on the primary connection")
	}
	short := packet(6, 52)
	binary.BigEndian.PutUint16(short[20:22], 1235)
	if !interactiveIP(short) {
		t.Fatal("another connection must still receive priority")
	}
	syn := packet(6, 20)
	syn[33] = 2
	if !interactiveIP(syn) || !interactiveIP(packet(6, 52)) {
		t.Fatal("a new connection reusing a tuple must receive priority")
	}
	fragment := packet(1, 64)
	fragment[6] = 0x20
	if interactiveIP(fragment) || interactiveIP(packet(253, 80)) {
		t.Fatal("fragments and recovery frames cannot consume priority lanes")
	}
}
