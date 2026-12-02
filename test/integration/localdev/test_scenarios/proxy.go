package test_scenarios

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/siti-nabila/rest-orc/internal/localdev"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func forwarding(t *testing.T) {
	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "original")
	r := httptest.NewRequest(http.MethodPost, "/api/v1/users/login?value=a%2Bb&value=c", strings.NewReader(`{"value":1}`)).WithContext(ctx)
	r.Header.Set("Authorization", "Bearer fixture")
	r.Header.Set("Origin", "https://localhost:8443")
	for _, key := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-IP"} {
		r.Header.Set(key, "forged")
	}
	calls := 0
	h := localdev.NewHandler(8080, roundTrip(func(out *http.Request) (*http.Response, error) {
		calls++
		if out.URL.Host != "127.0.0.1:8080" || (out.Host != "" && out.Host != out.URL.Host) || out.URL.Scheme != "http" || out.URL.RawQuery != r.URL.RawQuery || out.Context().Value(contextKey{}) != "original" {
			t.Error("target, query or context changed")
		}
		for _, key := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-IP"} {
			if out.Header.Get(key) != "" {
				t.Errorf("untrusted header forwarded: %s", key)
			}
		}
		body, _ := io.ReadAll(out.Body)
		if string(body) != `{"value":1}` || out.Header.Get("Authorization") != "Bearer fixture" || out.Header.Get("Origin") != "https://localhost:8443" {
			t.Error("body or auth/browser headers changed")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Set-Cookie": {"first=one", "second=two"}}, Body: io.NopCloser(strings.NewReader("OK"))}, nil
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if calls != 1 || w.Code != 200 || w.Body.String() != "OK" || len(w.Header().Values("Set-Cookie")) != 2 {
		t.Fatal("response or repeated cookies lost")
	}
}

func boundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
		mutate func(*http.Request)
		status int
	}{
		{"absolute target", "http://external.invalid/path", func(*http.Request) {}, 400},
		{"network path", "//external.invalid/path", func(*http.Request) {}, 400},
		{"chunked", "/", func(r *http.Request) { r.TransferEncoding = []string{"chunked"} }, 400},
		{"oversized", "/", func(r *http.Request) { r.ContentLength = 4*1024*1024 + 1 }, 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := localdev.NewHandler(8080, roundTrip(func(*http.Request) (*http.Response, error) {
				t.Fatal("ineligible request reached upstream")
				return nil, nil
			}))
			r := httptest.NewRequest("POST", tc.target, nil)
			tc.mutate(r)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d", w.Code, tc.status)
			}
		})
	}
}

func responses(t *testing.T) {
	h := localdev.NewHandler(8080, roundTrip(func(*http.Request) (*http.Response, error) { return nil, errors.New("private-sentinel") }))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 502 || strings.Contains(w.Body.String(), "private-sentinel") {
		t.Fatal("upstream error not mapped safely")
	}
	h = localdev.NewHandler(8080, roundTrip(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Length": {"999"}}, Body: http.NoBody}, nil
	}))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("HEAD", "/", nil))
	if w.Code != 200 || w.Header().Get("Content-Length") != "999" || w.Body.Len() != 0 {
		t.Fatal("HEAD representation length or empty body lost")
	}
}
