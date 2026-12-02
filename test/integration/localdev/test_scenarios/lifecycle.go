package test_scenarios

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/siti-nabila/rest-orc/internal/localdev"
)

func fixture(t *testing.T) (localdev.Config, *x509.CertPool) {
	t.Helper()
	server := httptest.NewTLSServer(http.NotFoundHandler())
	certificate := server.TLS.Certificates[0]
	server.Close()
	key, err := x509.MarshalPKCS8PrivateKey(certificate.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfg := localdev.Config{Port: freePort(t), UpstreamPort: 8080, CertificateFile: filepath.Join(dir, "cert.pem"), KeyFile: filepath.Join(dir, "key.pem")}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Certificate[0]})
	for path, data := range map[string][]byte{cfg.CertificateFile: certPEM, cfg.KeyFile: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM(certPEM)
	return cfg, roots
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return port
}

func assertClosed(t *testing.T, port int) {
	t.Helper()
	conn, err := net.DialTimeout("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
	if err == nil {
		conn.Close()
		t.Fatal("HTTPS listener leaked")
	}
}

func cancellation(t *testing.T) {
	t.Setenv("REST_ORC_LOCAL_TEST_CHILD", "wait")
	cfg, roots := fixture(t)
	var err error
	cfg.Binary, err = os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Set-Cookie", "one=1; Secure; HttpOnly")
		w.Header().Add("Set-Cookie", "two=2; Secure; HttpOnly")
		w.Write([]byte("OK"))
	}))
	defer upstream.Close()
	parsed, _ := url.Parse(upstream.URL)
	cfg.UpstreamPort, _ = strconv.Atoi(parsed.Port())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- localdev.Run(ctx, cfg) }()
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS13}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: time.Second}
	deadline := time.Now().Add(5 * time.Second)
	for {
		response, requestErr := client.Get("https://127.0.0.1:" + strconv.Itoa(cfg.Port) + "/livez")
		if requestErr == nil {
			body, _ := io.ReadAll(response.Body)
			response.Body.Close()
			if response.StatusCode != 200 || string(body) != "OK" || response.TLS.Version != tls.VersionTLS13 || len(response.Header.Values("Set-Cookie")) != 2 {
				t.Error("verified TLS response or cookies changed")
			}
			break
		}
		select {
		case runErr := <-done:
			t.Fatalf("runner failed before ready: %v", runErr)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("TLS listener not ready: %v", requestErr)
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("runner did not reap child and stop")
	}
	assertClosed(t, cfg.Port)
}

func failures(t *testing.T) {
	cfg, _ := fixture(t)
	cfg.Binary = filepath.Join(t.TempDir(), "missing-binary")
	if err := localdev.Run(context.Background(), cfg); err == nil {
		t.Fatal("missing REST binary accepted")
	}
	assertClosed(t, cfg.Port)
	t.Setenv("REST_ORC_LOCAL_TEST_CHILD", "fail")
	cfg.Binary, _ = os.Executable()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var exitErr *exec.ExitError
	if err := localdev.Run(ctx, cfg); !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("child exit error lost: %v", err)
	}
	assertClosed(t, cfg.Port)
	cfg.KeyFile = filepath.Join(t.TempDir(), "missing-key")
	if err := localdev.Run(context.Background(), cfg); err == nil {
		t.Fatal("missing TLS key accepted")
	}
	assertClosed(t, cfg.Port)
}
