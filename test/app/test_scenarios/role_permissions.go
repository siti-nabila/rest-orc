package test_scenarios

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/siti-nabila/rest-orc/test/app/fixtures"
	"google.golang.org/grpc/connectivity"
)

func rolePermissionReplacementRoutes(t *testing.T) {
	app := newApplication(t, fixtures.ValidConfig())
	found := map[string]int{}
	for _, route := range app.HTTPServer.GetRoutes(true) {
		if strings.HasPrefix(route.Path, "/api/v1/roles") {
			if route.Method == "PUT" && route.Path == "/api/v1/roles/:role_id/permissions" {
				found["permissions"]++
				continue
			}
			if route.Method == "PATCH" && route.Path == "/api/v1/roles/:role_id/status" {
				found["status"]++
				continue
			}
			if route.Method == "PATCH" && route.Path == "/api/v1/roles/:role_id" {
				found["update"]++
				continue
			}
			if route.Method == "POST" && route.Path == "/api/v1/roles" {
				found["create"]++
				continue
			}
			if (route.Method != "GET" && route.Method != "HEAD") || (route.Path != "/api/v1/roles" && route.Path != "/api/v1/roles/options" && route.Path != "/api/v1/roles/:role_id") {
				t.Fatal("extra route", route.Method, route.Path)
			}
			if route.Method == "GET" {
				found[route.Path]++
			}
		}
	}
	if len(found) != 7 {
		t.Fatal(found)
	}
	for _, n := range found {
		if n != 1 {
			t.Fatal(found)
		}
	}
	for _, mode := range []string{"missing bearer", "cookie only", "preflight", "denied origin"} {
		req := httptest.NewRequest("PUT", "/api/v1/roles/bad/permissions", strings.NewReader("{"))
		want := 401
		switch mode {
		case "cookie only":
			req.Header.Set("Cookie", "__Secure-refresh=forged")
		case "preflight":
			req.Method = "OPTIONS"
			req.Header.Set("Origin", "https://app.example.test")
			req.Header.Set("Access-Control-Request-Method", "PUT")
			want = 204
		case "denied origin":
			req.Header.Set("Origin", "https://evil.test")
			want = 403
		}
		res, err := app.HTTPServer.Test(req)
		body := readResponseBody(t, res, err)
		if res.StatusCode != want || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" {
			t.Fatal(mode, res.StatusCode, body)
		}
	}
	if app.AuthConnection.Connection().(interface{ GetState() connectivity.State }).GetState() != connectivity.Idle {
		t.Fatal("early RPC")
	}
}
