// Package subscription authenticates an alternate HTTPS listener before the
// client discloses a bearer URL to a different port on the same host.
package subscription

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
)

const ProofPath = "/.well-known/btawg-subscription/"
const ProofHeader = "Btawg-Subscription-Proof"

// Proof binds knowledge of the existing token to this TLS connection.
// A different service cannot replay a proof obtained from the real hub.
func Proof(state tls.ConnectionState, token string) (string, error) {
	binding, err := state.ExportKeyingMaterial("EXPORTER-btawg-subscription-v1", nil, 32)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write(binding)
	return hex.EncodeToString(mac.Sum(nil)), nil
}
