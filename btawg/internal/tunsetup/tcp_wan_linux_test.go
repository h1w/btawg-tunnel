package tunsetup

import (
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

func TestExtTCPWANOverlayBufferPreservesReno(t *testing.T) {
	rawLimit, err := os.ReadFile("/proc/sys/net/core/wmem_max")
	if err != nil {
		t.Skipf("cannot read kernel socket buffer limit: %v", err)
	}
	limit, err := strconv.Atoi(strings.TrimSpace(string(rawLimit)))
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range []struct {
		name    string
		request int
		control func(string, string, syscall.RawConn) error
	}{{"stock", 1 << 20, OverlayTCP}, {"wan", 4 << 20, ExtTCPWANOverlayTCP}} {
		t.Run(profile.name, func(t *testing.T) {
			lc := net.ListenConfig{Control: profile.control}
			listener, err := lc.Listen(t.Context(), "tcp4", "127.0.0.1:0")
			if profile.name == "wan" && limit < profile.request {
				if listener != nil {
					listener.Close()
				}
				if err == nil || !strings.Contains(err.Error(), "net.core.wmem_max") {
					t.Fatalf("expected clear clamp error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			raw, err := listener.(*net.TCPListener).SyscallConn()
			if err != nil {
				t.Fatal(err)
			}
			var cc string
			var snd int
			var sockErr error
			if err := raw.Control(func(fd uintptr) {
				cc, sockErr = unix.GetsockoptString(int(fd), unix.IPPROTO_TCP, unix.TCP_CONGESTION)
				if sockErr == nil {
					snd, sockErr = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_SNDBUF)
				}
			}); err != nil {
				t.Fatal(err)
			}
			if sockErr != nil || cc != "reno" || snd != 2*min(limit, profile.request) {
				t.Fatalf("socket CC=%q SO_SNDBUF=%d err=%v for request %d", cc, snd, sockErr, profile.request)
			}
		})
	}
}
