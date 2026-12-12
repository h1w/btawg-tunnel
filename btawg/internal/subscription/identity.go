package subscription

import (
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"math/big"
	"strings"
	"time"
)

// Only the public client ID goes in SNI. The suffix is never resolved by DNS.
const NameSuffix = ".subscription.btawg.invalid"

func ClientID(name string) (string, bool) {
	id, ok := strings.CutSuffix(name, NameSuffix)
	if !ok || len(id) != 16 {
		return "", false
	}
	_, err := hex.DecodeString(id)
	return id, err == nil
}

// A subscription already shares 32 random bytes between client and hub.
// Derive a dedicated per-link signing key, never the VPN identity. The
// certificate is local to this one transport and is never installed globally.
func LinkCertificate(id, token string) (tls.Certificate, error) {
	seed, err := hkdf.Key(sha256.New, []byte(token), nil, "btawg/subscription/tls/v1", ed25519.SeedSize)
	if err != nil {
		return tls.Certificate{}, err
	}
	key := ed25519.NewKeyFromSeed(seed)
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		DNSNames:     []string{id + NameSuffix},
		NotBefore:    time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, key.Public(), key)
	if err != nil {
		return tls.Certificate{}, err
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: parsed}, nil
}
