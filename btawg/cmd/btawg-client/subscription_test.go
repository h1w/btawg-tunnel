package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"bittorrent-tunnel/btawg/internal/client"
	"bittorrent-tunnel/btawg/internal/config"
	"bittorrent-tunnel/btawg/internal/subscription"
)

func TestRefreshSubscriptionPreservesLocalSettings(t *testing.T) {
	profile := config.ClientConfig{
		Version: config.ClientVersion, ClientIP: "10.77.0.2", ServerIP: "10.77.0.1", Subnet: "10.77.0.0/24",
		ServerPubKey: strings.Repeat("01", 32), ClientPrivKey: strings.Repeat("02", 32), ClientPubKey: strings.Repeat("03", 32),
		InfoHash: strings.Repeat("04", 20), Transport: config.ModeExtTCP, CarrierEndpoint: "192.0.2.1:6881",
	}
	old, err := profile.ImportString()
	if err != nil {
		t.Fatal(err)
	}
	profile.CarrierEndpoint = "192.0.2.2:6881"
	newImport, err := profile.ImportString()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, body string
		status     int
		wantChange bool
		wantError  bool
	}{
		{"changed", newImport + "\n", 200, true, false},
		{"unchanged", old + "\n", 200, false, false},
		{"malformed", "btawg://bogus", 200, false, true},
		{"oversized", strings.Repeat("x", (64<<10)+1), 200, false, true},
		{"revoked", "not found", 404, false, true},
		{"redirect", "", 302, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/elsewhere" {
					t.Error("subscription refresh followed a redirect")
				}
				w.Header().Set("Location", "/elsewhere")
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer s.Close()
			path := filepath.Join(t.TempDir(), "client.json")
			saved := client.ManagedConfig{
				Import: old, SubscriptionURL: s.URL + "/sub/example", Enabled: []string{config.ModeReqTCP},
				ListenIP: "127.0.0.4", TUNName: "my-tun", SOCKSBasePort: 12080,
				Credentials: client.Credentials{Username: "local-user", Password: "local-pass"},
				Balancers:   map[string][]string{"adaptive": {config.ModeReqTCP}},
				Routes:      map[int]string{1080: "remote"},
			}
			if err := saved.Save(path); err != nil {
				t.Fatal(err)
			}
			applied := 0
			changed, err := refreshSubscription(context.Background(), s.Client(), path, func(save func() error) error {
				applied++
				return save()
			})
			if changed != tc.wantChange || (err != nil) != tc.wantError || (applied != 0) != tc.wantChange {
				t.Fatalf("changed=%t, apply count=%d, error=%v", changed, applied, err)
			}
			got, err := client.LoadManagedConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantChange {
				saved.Import = newImport
			}
			if !reflect.DeepEqual(saved, got) {
				t.Fatal("refresh did not preserve local settings and expected import")
			}
		})
	}
}

func TestRefreshSubscriptionMigratesV1ImportInPlace(t *testing.T) {
	profile := config.ClientConfig{
		Version: config.ClientVersion, ClientIP: "10.77.0.2", ServerIP: "10.77.0.1", Subnet: "10.77.0.0/24",
		ServerPubKey: strings.Repeat("01", 32), ClientPrivKey: strings.Repeat("02", 32), ClientPubKey: strings.Repeat("03", 32),
		InfoHash: strings.Repeat("04", 20), Transport: config.ModeExtTCP, CarrierEndpoint: "192.0.2.2:6881",
		CarrierHashes: map[string]string{
			config.ModeExtTCP: strings.Repeat("04", 20),
			config.ModeReqTCP: strings.Repeat("05", 20),
		},
		AWGEndpoint: "192.0.2.2:51821", WGEndpoint: "192.0.2.2:51820",
	}
	v2, err := profile.ImportString()
	if err != nil {
		t.Fatal(err)
	}
	legacy := profile
	legacy.Version = 1
	v1, err := legacy.ImportString()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := config.ParseImportString(v1); err == nil {
		t.Fatal("fixture v1 import unexpectedly accepted by current parser")
	}

	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, v2+"\n")
	}))
	defer s.Close()
	path := filepath.Join(t.TempDir(), "managed", "client.json")
	saved := client.ManagedConfig{
		Import: v1, SubscriptionURL: s.URL + "/sub/example",
		Enabled: []string{config.ModeReqTCP}, ListenIP: "127.0.0.4", TUNName: "my-tun", SOCKSBasePort: 12080,
		Credentials: client.Credentials{Username: "local-user", Password: "local-pass"},
		Balancers:   map[string][]string{"adaptive": {config.ModeReqTCP}},
		Routes:      map[int]string{1080: "remote"},
	}
	if err := saved.Save(path); err != nil {
		t.Fatal(err)
	}

	// Activation must boot offline with the new profile, without overwriting
	// the only import the previous executable can use on rollback.
	if err := prepareUpdateProfile(t.Context(), s.Client(), path); err != nil {
		t.Fatal(err)
	}
	onDisk, err := client.LoadManagedConfig(path)
	if err != nil || !reflect.DeepEqual(onDisk, saved) {
		t.Fatal("preparation changed the previous service configuration", err)
	}
	effective, err := onDisk.RuntimeProfile(path)
	if err != nil || effective.Version != 2 || effective.CarrierEndpoint != profile.CarrierEndpoint {
		t.Fatal("prepared profile unavailable at startup", err)
	}
	completeTestRefresh(t, s, path, saved, v2)
	onDisk.SubscriptionURL += "/replacement"
	if _, err := onDisk.RuntimeProfile(path); err == nil {
		t.Fatal("reused prepared profile after the subscription changed")
	}
	onDisk = saved
	onDisk.Import += " "
	if _, err := onDisk.RuntimeProfile(path); err == nil {
		t.Fatal("reused prepared profile after the enrollment changed")
	}
}

func TestSubscriptionRedirectDoesNotExposeBearer(t *testing.T) {
	const token = "sensitive-fixture-token"
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/"+token+"/%zz")
		w.WriteHeader(http.StatusFound)
	}))
	defer s.Close()
	_, err := fetchSubscription(t.Context(), s.Client(), s.URL+"/"+token, nil)
	if err == nil || strings.Contains(err.Error(), token) {
		t.Fatalf("did not return a safe redirect failure: %v", err)
	}
}

// Explicit refresh still replaces the stored legacy import after activation.
func completeTestRefresh(t *testing.T, s *httptest.Server, path string, saved client.ManagedConfig, v2 string) {
	t.Helper()

	changed, err := refreshSubscription(context.Background(), s.Client(), path, func(save func() error) error { return save() })
	if err != nil || !changed {
		t.Fatalf("refresh changed=%t, err=%v", changed, err)
	}
	got, err := client.LoadManagedConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Import != v2 {
		t.Fatal("saved import was not replaced with the v2 subscription profile")
	}
	migrated, err := config.ParseImportString(got.Import)
	if err != nil {
		t.Fatalf("migrated import is not runnable: %v", err)
	}
	if migrated.Version != config.ClientVersion {
		t.Fatalf("migrated import version = %d, want %d", migrated.Version, config.ClientVersion)
	}
	saved.Import = v2
	if !reflect.DeepEqual(saved, got) {
		t.Fatal("refresh did not preserve enabled modes, balancers, credentials, routes or listen settings")
	}
}

func TestSubscriptionRequestError(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{x509.UnknownAuthorityError{}, "untrusted"},
		{x509.HostnameError{}, "does not match"},
		{x509.CertificateInvalidError{Reason: x509.Expired}, "expired"},
		{syscall.ECONNREFUSED, "refused"},
		{context.DeadlineExceeded, "timed out"},
	} {
		got := subscriptionRequestError(&url.Error{Op: "Get", URL: "https://example.org/sub/secret", Err: tc.err}).Error()
		if !strings.Contains(got, tc.want) || strings.Contains(got, "secret") {
			t.Errorf("want %q, got %q", tc.want, got)
		}
	}
}

func TestSubscriptionBackup(t *testing.T) {
	const id = "0123456789abcdef"
	token := id + "." + strings.Repeat("A", 43)
	link := "https://127.0.0.1:2228/sub/" + token
	profile := config.ClientConfig{
		Version: config.ClientVersion, ClientIP: "10.77.0.2", ServerIP: "10.77.0.1", Subnet: "10.77.0.0/24",
		ServerPubKey: strings.Repeat("01", 32), ClientPrivKey: strings.Repeat("02", 32), ClientPubKey: strings.Repeat("03", 32),
		InfoHash: strings.Repeat("04", 20), Transport: config.ModeExtTCP, CarrierEndpoint: "192.0.2.1:6881",
	}
	raw, err := profile.ImportString()
	if err != nil {
		t.Fatal(err)
	}
	primary := &http.Client{Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ETIMEDOUT}
	}}}
	var gets atomic.Int32
	var replay string
	var once sync.Once
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" && r.URL.Path == subscription.ProofPath+id {
			once.Do(func() {
				var err error
				replay, err = subscription.Proof(*r.TLS, token)
				if err != nil {
					t.Error(err)
				}
			})
			w.Header().Set(subscription.ProofHeader, replay)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		gets.Add(1)
		if r.URL.Path != "/sub/"+token {
			t.Error("wrong profile path")
		}
		io.WriteString(w, raw)
	}))
	defer s.Close()
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != "127.0.0.1:443" {
			t.Errorf("unexpected backup %s", addr)
		}
		d := tls.Dialer{Config: s.Client().Transport.(*http.Transport).TLSClientConfig}
		return d.DialContext(ctx, network, s.Listener.Addr().String())
	}
	got, err := fetchSubscriptionWithDial(t.Context(), primary, link, nil, dial)
	if err != nil || got.url != link || got.profile != raw {
		t.Fatal("failed to fetch with original link", err)
	}
	_, err = fetchSubscriptionWithDial(t.Context(), primary, link, nil, dial)
	if err == nil || strings.Contains(err.Error(), token) || gets.Load() != 1 {
		t.Fatal("replayed proof accepted or token exposed")
	}
	u, _ := url.Parse(link)
	if _, _, ok := subscriptionBackup(u, x509.UnknownAuthorityError{}); ok {
		t.Fatal("retried certificate failure")
	}
}

func TestSubscriptionWithoutPublicCertificate(t *testing.T) {
	const id = "0123456789abcdef"
	token := id + "." + strings.Repeat("A", 43)
	link := "https://127.0.0.1:2228/sub/" + token
	profile := config.ClientConfig{
		Version: config.ClientVersion, ClientIP: "10.77.0.2", ServerIP: "10.77.0.1", Subnet: "10.77.0.0/24",
		ServerPubKey: strings.Repeat("01", 32), ClientPrivKey: strings.Repeat("02", 32), ClientPubKey: strings.Repeat("03", 32),
		InfoHash: strings.Repeat("04", 20), Transport: config.ModeExtTCP, CarrierEndpoint: "192.0.2.1:6881",
	}
	raw, err := profile.ImportString()
	if err != nil {
		t.Fatal(err)
	}
	var gets atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gets.Add(1)
		if r.URL.Path != "/sub/"+token || r.TLS.Version != tls.VersionTLS13 {
			t.Error("wrong request")
		}
		io.WriteString(w, raw)
	}))
	defer server.Close()
	server.TLS = &tls.Config{GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
		clientID, ok := subscription.ClientID(hello.ServerName)
		if !ok || clientID != id {
			return nil, io.EOF
		}
		pair, err := subscription.LinkCertificate(id, token)
		return &tls.Config{Certificates: []tls.Certificate{pair}}, err
	}}
	server.StartTLS()
	hc := &http.Client{Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != "127.0.0.1:2228" {
			t.Error("unexpected port")
		}
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}}}
	got, err := fetchSubscription(t.Context(), hc, link, nil)
	if err != nil || got.url != link || got.profile != raw {
		t.Fatal("failed to fetch with original link", err)
	}
	wrong := strings.Replace(link, "AAA", "BAA", 1)
	_, err = fetchSubscription(t.Context(), hc, wrong, nil)
	if err == nil || strings.Contains(err.Error(), "BAA") || gets.Load() != 1 {
		t.Fatal("invalid key reached HTTP handler or leaked")
	}
}
