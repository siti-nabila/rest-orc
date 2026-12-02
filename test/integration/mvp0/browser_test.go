package mvp0_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

type browserFixture struct {
	certificate tls.Certificate
	chromium    string
	playwright  string
	allowed     string
	unlisted    string
}

func startBrowserFixture(t *testing.T) *browserFixture {
	t.Helper()
	b := &browserFixture{chromium: os.Getenv("MVP0_IAM_BROWSER_CHROMIUM"), playwright: os.Getenv("MVP0_IAM_BROWSER_PLAYWRIGHT")}
	cert, key := os.Getenv("MVP0_IAM_BROWSER_CERT_FILE"), os.Getenv("MVP0_IAM_BROWSER_KEY_FILE")
	if b.chromium == "" && b.playwright == "" && cert == "" && key == "" {
		return nil
	}
	for _, path := range []string{b.chromium, b.playwright, cert, key} {
		if !filepath.IsAbs(path) {
			t.Fatal("browser opt-in requires four absolute executable, module and TLS file paths")
		}
	}
	info, err := os.Lstat(key)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		t.Fatal("browser TLS key must be a private regular file")
	}
	b.certificate, err = tls.LoadX509KeyPair(cert, key)
	if err != nil || b.certificate.Leaf == nil || b.certificate.Leaf.VerifyHostname("localhost") != nil {
		t.Fatal("invalid local browser HTTPS key pair or localhost SAN")
	}
	b.allowed = b.servePage(t)
	b.unlisted = b.servePage(t)
	return b
}

func (b *browserFixture) https(listener net.Listener) net.Listener {
	return tls.NewListener(listener, &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{b.certificate}})
}

func (b *browserFixture) servePage(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal("bind browser fixture page")
	}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><title>IAM browser fixture</title>"))
	})}
	done := make(chan error, 1)
	go func() { done <- server.Serve(b.https(listener)) }()
	t.Cleanup(func() {
		_ = server.Close()
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			t.Error("browser fixture page listener failed")
		}
	})
	return "https://localhost:" + strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
}

func (b *browserFixture) check(h rest, phase, first, member string) {
	h.t.Helper()
	if b == nil {
		return
	}
	input, err := json.Marshal(struct {
		API, Allowed, Unlisted, Chromium, Playwright, Phase, First, Member, Users string
	}{h.base, b.allowed, b.unlisted, b.chromium, b.playwright, phase, first, member, users})
	if err != nil {
		h.t.Fatal("encode browser fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "browser.cjs")
	cmd.Stdin = bytes.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		// JS emits only fixed stage names; do not print arbitrary child output or errors.
		for _, stage := range []string{"launch", "allowed page TLS", "unlisted page TLS", "Member denial", "direct GET parity", "native preflight", "unlisted CORS", "same-bearer denial"} {
			if string(out) == "FAIL "+stage+"\n" {
				h.t.Fatalf("browser acceptance failed at %s", stage)
			}
		}
		h.t.Fatal("browser fixture failed or timed out")
	}
	var result struct{ Version, Result string }
	if json.Unmarshal(out, &result) != nil || result.Version == "" || result.Result != "passed" {
		h.t.Fatal("browser did not report verified results")
	}
	h.t.Logf("Chromium %s: native HTTPS/CORS stage %s passed", result.Version, phase)
}
