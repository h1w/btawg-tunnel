package carrier

import (
	"fmt"
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestExtTCPWANSocketSettings(t *testing.T) {
	ctx := t.Context()
	stock := net.ListenConfig{Control: TCPControl}
	stockListener, err := stock.Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer stockListener.Close()
	stockOptions := readTCPSocketOptions(t, stockListener.(syscall.Conn))
	if stockOptions != (tcpSocketOptions{cc: "bbr", snd: 8 << 20, rcv: 8 << 20}) {
		t.Skipf("requires BBR and 4 MiB kernel socket buffer caps; stock yielded %+v", stockOptions)
	}

	rmem, err := os.ReadFile("/proc/sys/net/ipv4/tcp_rmem")
	if err != nil {
		t.Fatal(err)
	}
	var low, initial, high int
	if _, err := fmt.Sscan(string(rmem), &low, &initial, &high); err != nil {
		t.Fatal(err)
	}
	warm := net.ListenConfig{Control: ExtTCPWANHubControl}
	listener, err := warm.Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	expectedHub := tcpSocketOptions{cc: "bbr", snd: 8 << 20, rcv: initial}
	if got := readTCPSocketOptions(t, listener.(syscall.Conn)); got != expectedHub {
		t.Fatalf("warm listener = %+v, want %+v", got, expectedHub)
	}

	dialer := net.Dialer{Control: ExtTCPWANClientControl, Timeout: time.Second}
	client, err := dialer.DialContext(ctx, "tcp4", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	if err := listener.(*net.TCPListener).SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	accepted, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer accepted.Close()
	if got := readTCPSocketOptions(t, accepted.(syscall.Conn)); got != expectedHub {
		t.Fatalf("accepted socket = %+v, want inherited %+v", got, expectedHub)
	}
	if got := readTCPSocketOptions(t, client.(syscall.Conn)); got != stockOptions {
		t.Fatalf("client socket = %+v, want stock options %+v", got, stockOptions)
	}
}

type tcpSocketOptions struct {
	cc       string
	snd, rcv int
}

func readTCPSocketOptions(t *testing.T, conn syscall.Conn) tcpSocketOptions {
	t.Helper()
	raw, err := conn.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var got tcpSocketOptions
	var sockErr error
	if err := raw.Control(func(fd uintptr) {
		s := int(fd)
		if got.cc, sockErr = unix.GetsockoptString(s, unix.IPPROTO_TCP, unix.TCP_CONGESTION); sockErr != nil {
			return
		}
		if got.snd, sockErr = unix.GetsockoptInt(s, unix.SOL_SOCKET, unix.SO_SNDBUF); sockErr != nil {
			return
		}
		got.rcv, sockErr = unix.GetsockoptInt(s, unix.SOL_SOCKET, unix.SO_RCVBUF)
	}); err != nil {
		t.Fatal(err)
	}
	if sockErr != nil {
		t.Fatal(sockErr)
	}
	return got
}
