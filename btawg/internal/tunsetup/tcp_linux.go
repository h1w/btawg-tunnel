package tunsetup

import (
	"errors"
	"fmt"
	"net"
	"syscall"

	"golang.org/x/sys/unix"
)

// BindOwnedDevice preserves Linux device binding; Windows binds by adapter identity.
func BindOwnedDevice(_ interface{}, name string) func(string, string, syscall.RawConn) error {
	return BindDevice(name)
}

// OverlayTCP selects Reno only on the kernel TCP leg inside the carrier.
// Bursty ACKs and transient carrier queues can make CUBIC HyStart exit slow
// start far below the path's bandwidth-delay product. Bound the inner send
// buffer so backpressure reaches the proxy before it fills the TUN queue.
func OverlayTCP(_, _ string, conn syscall.RawConn) error {
	return overlayTCP(conn, false, 1<<20)
}

// ExtTCPWANOverlayTCP retains Reno and requests a 4 MiB send buffer for
// the opt-in Ext/TCP SOCKS upstream socket.
func ExtTCPWANOverlayTCP(_, _ string, conn syscall.RawConn) error {
	return overlayTCP(conn, false, 4<<20)
}

// TuneExtTCPWANRelay adjusts an accepted WAN relay socket. The listener and
// other relay sockets keep their existing policy and low system buffer limits
// do not prevent the hub from starting.
func TuneExtTCPWANRelay(conn *net.TCPConn, sendBuffer int) {
	raw, err := conn.SyscallConn()
	if err != nil {
		return
	}
	_ = overlayTCP(raw, false, sendBuffer)
}

// NativeSOCKSTCP uses BBR on native SOCKS data sockets and preserves the
// existing per-socket memory bound even when BBR is unavailable.
func NativeSOCKSTCP(_, _ string, conn syscall.RawConn) error {
	return overlayTCP(conn, true, 1<<20)
}

func overlayTCP(conn syscall.RawConn, native bool, sndbuf int) error {
	var sockErr error
	if err := conn.Control(func(fd uintptr) {
		sockErr = unix.SetsockoptString(int(fd), unix.IPPROTO_TCP, unix.TCP_CONGESTION, "reno")
		if sockErr == nil && native {
			sockErr = preferBBR(int(fd))
		}
		if sockErr == nil && sndbuf > 0 {
			sockErr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_SNDBUF, sndbuf)
		}
		if sockErr == nil && sndbuf == 4<<20 {
			var effective int
			effective, sockErr = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_SNDBUF)
			if sockErr == nil && effective != 2*sndbuf {
				sockErr = fmt.Errorf("SO_SNDBUF effective size %d, want %d (check net.core.wmem_max)", effective, 2*sndbuf)
			}
		}
	}); err != nil {
		return err
	}
	if sockErr != nil {
		return fmt.Errorf("set overlay TCP options: %w", sockErr)
	}
	return nil
}

// RelayTCP selects BBR for the VPN-facing sender without replacing TCP
// autotuning or changing a sysctl. Accepted sockets inherit the listener policy.
func RelayTCP(_, _ string, conn syscall.RawConn) error {
	var optionErr error
	if err := conn.Control(func(fd uintptr) { optionErr = preferBBR(int(fd)) }); err != nil {
		return err
	}
	return optionErr
}

func preferBBR(fd int) error {
	err := unix.SetsockoptString(fd, unix.IPPROTO_TCP, unix.TCP_CONGESTION, "bbr")
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.EPERM) || errors.Is(err, unix.ENOPROTOOPT) {
		return nil
	}
	return err
}

// BindDevice restricts a socket to the named tunnel interface.
func BindDevice(name string) func(string, string, syscall.RawConn) error {
	return func(_, _ string, conn syscall.RawConn) error {
		var bindErr error
		if err := conn.Control(func(fd uintptr) {
			bindErr = unix.BindToDevice(int(fd), name)
		}); err != nil {
			return err
		}
		return bindErr
	}
}
