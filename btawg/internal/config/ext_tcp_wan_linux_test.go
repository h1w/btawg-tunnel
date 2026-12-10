package config

import (
	"net/netip"
	"testing"
)

func TestExtTCPWANSettingsAreLocalAndScoped(t *testing.T) {
	const endpoint = "192.0.2.1:16882"
	t.Setenv("BTAWG_EXT_TCP_WAN_ENDPOINT", endpoint)
	t.Setenv("BTAWG_EXT_TCP_WAN_LISTEN", "0.0.0.0:16882")
	if got, err := ExtTCPWANEndpoint(ModeExtTCP); err != nil || got != netip.MustParseAddrPort(endpoint) {
		t.Fatalf("Ext/TCP endpoint = %v, %v", got, err)
	}
	for _, mode := range []string{ModeExtUTP, ModeReqTCP, ModeTLSExtTCP, ModeAWG, ModeWG} {
		if got, err := ExtTCPWANEndpoint(mode); err != nil || got.IsValid() {
			t.Fatalf("%s unexpectedly selects profile: %v, %v", mode, got, err)
		}
	}
	if got, err := ExtTCPWANListen(6881); err != nil || got.String() != "0.0.0.0:16882" {
		t.Fatalf("Ext/TCP listener = %v, %v", got, err)
	}
	if _, err := ExtTCPWANListen(16882); err == nil {
		t.Fatal("enabled profile on the stock wildcard TCP port")
	}
	for _, invalid := range []string{"0.0.0.0:16882", "192.0.2.1:0", "[::1]:16882", "hub.example:16882", "224.1.1.1:16882"} {
		t.Setenv("BTAWG_EXT_TCP_WAN_ENDPOINT", invalid)
		if _, err := ExtTCPWANEndpoint(ModeExtTCP); err == nil {
			t.Fatalf("accepted invalid endpoint %q", invalid)
		}
	}
	t.Setenv("BTAWG_EXT_TCP_WAN_ENDPOINT", "")
	t.Setenv("BTAWG_EXT_TCP_WAN_LISTEN", "")
	if got, err := ExtTCPWANEndpoint(ModeExtTCP); err != nil || got.IsValid() {
		t.Fatalf("unset endpoint should keep stock: %v, %v", got, err)
	}
	if got, err := ExtTCPWANListen(6881); err != nil || got.IsValid() {
		t.Fatalf("unset listener should keep stock: %v, %v", got, err)
	}
}
