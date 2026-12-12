package carrier

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/windows"
)

// TCPControl sizes the buffers before the TCP handshake. Congestion control
// remains the Windows host's choice.
func TCPControl(_, _ string, conn syscall.RawConn) error {
	var sockErr error
	if err := conn.Control(func(fd uintptr) {
		sock := windows.Handle(fd)
		sockErr = windows.SetsockoptInt(sock, windows.SOL_SOCKET, windows.SO_RCVBUF, 4<<20)
		if sockErr == nil {
			sockErr = windows.SetsockoptInt(sock, windows.SOL_SOCKET, windows.SO_SNDBUF, 4<<20)
		}
	}); err != nil {
		return err
	}
	if sockErr != nil {
		return fmt.Errorf("set TCP carrier buffers: %w", sockErr)
	}
	return nil
}

func TCPHubControl(network, addr string, conn syscall.RawConn) error {
	return TCPControl(network, addr, conn)
}

// The WAN profile uses the normal Windows TCP buffers and congestion control.
// The dedicated Linux hub listener and authenticated priority lanes are shared.
func ExtTCPWANClientControl(network, addr string, conn syscall.RawConn) error {
	return TCPControl(network, addr, conn)
}

func ExtTCPWANHubControl(_, _ string, _ syscall.RawConn) error {
	return fmt.Errorf("Ext/TCP WAN profile is only supported on Linux")
}
