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
			data[32], data[33] = 5<<4, 16
		}
		return data
	}
	if !interactiveIP(packet(1, 64)) || !interactiveIP(packet(17, 40)) {
		t.Fatal("short ICMP and UDP should be eligible")
	}
	if !interactiveIP(packet(6, 52)) || interactiveIP(packet(6, 20)) || interactiveIP(packet(6, 1280)) {
		t.Fatal("only short TCP data should be eligible")
	}
	fin := packet(6, 20)
	fin[33] |= 1
	if !interactiveIP(fin) {
		t.Fatal("TCP termination should be eligible")
	}
	fragment := packet(1, 64)
	fragment[6] = 0x20
	if interactiveIP(fragment) || interactiveIP(packet(253, 80)) {
		t.Fatal("fragments and recovery frames cannot consume priority lanes")
	}
}
