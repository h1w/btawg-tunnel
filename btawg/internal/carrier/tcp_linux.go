package carrier

import (
	"errors"
	"fmt"
	"syscall"

	"golang.org/x/sys/unix"
)

// TCPControl gives the outer carrier room for a WAN-sized flight and uses
// BBR where available. No host setting or unrelated socket is changed.
func TCPControl(_, _ string, conn syscall.RawConn) error {
	return configureTCP(conn, true, false)
}

// TCPHubControl leaves the receive buffer under kernel autotuning on the
// shared listener while using BBR where available.
func TCPHubControl(_, _ string, conn syscall.RawConn) error {
	return configureTCP(conn, false, false)
}

// ExtTCPWANClientControl keeps the fixed buffers of the ordinary client
// carrier, but requires that BBR and the requested buffers are available.
func ExtTCPWANClientControl(_, _ string, conn syscall.RawConn) error {
	return configureTCP(conn, true, true)
}

// ExtTCPWANHubControl keeps the hub's send buffer and leaves SO_RCVBUF
// unset so accepted sockets can inherit Linux TCP receive autotuning.
func ExtTCPWANHubControl(_, _ string, conn syscall.RawConn) error {
	return configureTCP(conn, false, true)
}

const outerBufferRequest = 4 << 20

func configureTCP(conn syscall.RawConn, fixedReceive, strict bool) error {
	var optionErr error
	if err := conn.Control(func(fd uintptr) {
		s := int(fd)
		// Linux doubles the requested size and caps it at net.core.rmem_max.
		// Set before connect/listen so window scaling covers the buffer.
		if fixedReceive {
			if optionErr = unix.SetsockoptInt(s, unix.SOL_SOCKET, unix.SO_RCVBUF, outerBufferRequest); optionErr != nil {
				return
			}
		}
		if optionErr = unix.SetsockoptInt(s, unix.SOL_SOCKET, unix.SO_SNDBUF, outerBufferRequest); optionErr != nil {
			return
		}
		optionErr = unix.SetsockoptString(s, unix.IPPROTO_TCP, unix.TCP_CONGESTION, "bbr")
		if !strict || optionErr != nil {
			return
		}
		optionErr = requireOuterBuffer(s, unix.SO_SNDBUF, "SO_SNDBUF", "net.core.wmem_max")
		if optionErr == nil && fixedReceive {
			optionErr = requireOuterBuffer(s, unix.SO_RCVBUF, "SO_RCVBUF", "net.core.rmem_max")
		}
	}); err != nil {
		return err
	}
	if optionErr == nil || (!strict && (errors.Is(optionErr, unix.ENOENT) || errors.Is(optionErr, unix.EPERM) || errors.Is(optionErr, unix.ENOPROTOOPT))) {
		return nil // retain the host's algorithm if BBR isn't available to this process
	}
	if strict {
		return fmt.Errorf("Ext/TCP WAN socket requires BBR and uncapped buffers: %w", optionErr)
	}
	return fmt.Errorf("set TCP carrier congestion control: %w", optionErr)
}

func requireOuterBuffer(fd, option int, name, limit string) error {
	buf, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, option)
	if err != nil {
		return err
	}
	if buf != 2*outerBufferRequest {
		return fmt.Errorf("%s effective size %d, want %d (check %s)", name, buf, 2*outerBufferRequest, limit)
	}
	return nil
}
