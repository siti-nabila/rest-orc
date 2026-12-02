package localdev

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
)

// NewHandler always forwards to loopback and never trusts supplied client-IP claims.
// The caller owns transport cleanup; requests, credentials and errors are not logged.
func NewHandler(upstreamPort int, transport http.RoundTripper) http.Handler {
	target := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(upstreamPort)}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			request.Out.URL.RawQuery = request.In.URL.RawQuery
			request.Out.Header.Del("X-Real-IP")
		},
		Transport: transport,
		ErrorLog:  log.New(io.Discard, "", 0),
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "Local upstream unavailable", http.StatusBadGateway)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.IsAbs() || !strings.HasPrefix(request.URL.Path, "/") || strings.HasPrefix(request.URL.Path, "//") || len(request.TransferEncoding) != 0 || request.Header.Get("Transfer-Encoding") != "" {
			http.Error(w, "Invalid local proxy request", http.StatusBadRequest)
			return
		}
		const maxBody = 4 * 1024 * 1024
		if request.ContentLength > maxBody {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		if request.Body != nil {
			body, err := io.ReadAll(http.MaxBytesReader(w, request.Body, maxBody))
			request.Body.Close()
			if err != nil {
				http.Error(w, "Invalid or oversized request body", http.StatusRequestEntityTooLarge)
				return
			}
			request.Body = io.NopCloser(bytes.NewReader(body))
		}
		proxy.ServeHTTP(w, request)
	})
}
