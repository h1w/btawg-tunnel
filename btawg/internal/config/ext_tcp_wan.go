package config

import (
	"fmt"
	"net/netip"
	"os"
	"runtime"
)

const (
	extTCPWANEndpointEnv = "BTAWG_EXT_TCP_WAN_ENDPOINT"
	extTCPWANListenEnv   = "BTAWG_EXT_TCP_WAN_LISTEN"
)

// ExtTCPWANEndpoint returns the optional local override for a kernel TUN
// client's AWG Extended/TCP path. It is never supplied by an import.
func ExtTCPWANEndpoint(mode string) (netip.AddrPort, error) {
	if (runtime.GOOS != "linux" && runtime.GOOS != "windows") || CanonicalMode(mode) != ModeExtTCP {
		return netip.AddrPort{}, nil
	}
	return extTCPWANAddress(extTCPWANEndpointEnv, false)
}

// ExtTCPWANListen returns the optional dedicated AWG Extended/TCP hub
// address. The stock listener is wildcard-bound and must keep its port.
func ExtTCPWANListen(carrierPort int) (netip.AddrPort, error) {
	if runtime.GOOS != "linux" {
		return netip.AddrPort{}, nil
	}
	addr, err := extTCPWANAddress(extTCPWANListenEnv, true)
	if err == nil && addr.IsValid() && int(addr.Port()) == carrierPort {
		return netip.AddrPort{}, fmt.Errorf("%s must use a different TCP port than the stock carrier (%d)", extTCPWANListenEnv, carrierPort)
	}
	return addr, err
}

func extTCPWANAddress(key string, allowWildcard bool) (netip.AddrPort, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return netip.AddrPort{}, nil
	}
	addr, err := netip.ParseAddrPort(raw)
	if err != nil || !addr.Addr().Is4() || addr.Port() == 0 || addr.Addr().IsMulticast() ||
		addr.Addr() == netip.AddrFrom4([4]byte{255, 255, 255, 255}) || (!allowWildcard && addr.Addr().IsUnspecified()) {
		return netip.AddrPort{}, fmt.Errorf("%s must be an IPv4 TCP address with a nonzero port", key)
	}
	return addr, nil
}
