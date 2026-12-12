package main

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"bittorrent-tunnel/btawg/internal/subscription"
)

// Only retry a connection failure for a canonical hub link. HTTP errors,
// certificate failures and redirects must never trigger cross-port retries.
func subscriptionBackup(u *url.URL, err error) (string, string, bool) {
	var op *net.OpError
	if !(errors.As(err, &op) && op.Op == "dial" || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)) {
		return "", "", false
	}
	return subscriptionCredentials(u)
}

func subscriptionCredentials(u *url.URL) (string, string, bool) {
	token, ok := strings.CutPrefix(u.Path, "/sub/")
	if !ok || u.Port() != "2228" || u.RawQuery != "" || u.RawPath != "" {
		return "", "", false
	}
	id, secret, ok := strings.Cut(token, ".")
	if !ok || len(id) != 16 || len(secret) != 43 {
		return "", "", false
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", "", false
	}
	if _, err := base64.RawURLEncoding.Strict().DecodeString(secret); err != nil {
		return "", "", false
	}
	return id, token, true
}

// The transport can send the original GET only after the peer proves it
// knows the subscription token on this exact connection.
func backupTransport(host, id, token string, dial func(context.Context, string, string) (net.Conn, error)) *http.Transport {
	return &http.Transport{DisableKeepAlives: true, DialTLSContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		addr := net.JoinHostPort(host, "443")
		conn, err := dial(ctx, network, addr)
		if err != nil && remoteTLSAlert(err) {
			cfg, cfgErr := linkConfig(id, token)
			if cfgErr != nil {
				return nil, cfgErr
			}
			conn, err = (&tls.Dialer{Config: cfg}).DialContext(ctx, network, addr)
		}
		if err != nil {
			return nil, err
		}
		if err := verifySubscriptionPeer(ctx, conn.(*tls.Conn), addr, id, token); err != nil {
			conn.Close()
			return nil, err
		}
		return conn, nil
	}}
}

func verifySubscriptionPeer(ctx context.Context, conn *tls.Conn, addr, id, token string) error {
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	proof, err := subscription.Proof(conn.ConnectionState(), token)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+addr+subscription.ProofPath+id, nil)
	if err != nil {
		return err
	}
	if err := req.Write(conn); err != nil {
		return err
	}
	reader := bufio.NewReader(io.LimitReader(conn, 8192))
	resp, err := http.ReadResponse(reader, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent || resp.Close || reader.Buffered() != 0 || !hmac.Equal([]byte(resp.Header.Get(subscription.ProofHeader)), []byte(proof)) {
		return errors.New("subscription backup verification failed")
	}
	return conn.SetDeadline(time.Time{})
}

// A managed hub without a public certificate returns a TLS alert before
// receiving any HTTP request. Retry only canonical links and only against
// the same endpoint, with a trust pool containing exactly the link identity.
func remoteTLSAlert(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "remote error"
}

func linkTLS(u *url.URL, err error) *tls.Config {
	if !remoteTLSAlert(err) {
		return nil
	}
	id, token, ok := subscriptionCredentials(u)
	if !ok {
		return nil
	}
	cfg, _ := linkConfig(id, token)
	return cfg
}

func linkConfig(id, token string) (*tls.Config, error) {
	pair, err := subscription.LinkCertificate(id, token)
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	roots.AddCert(pair.Leaf)
	return &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: id + subscription.NameSuffix}, nil
}
