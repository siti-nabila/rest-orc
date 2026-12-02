package test_scenarios

import (
	"github.com/siti-nabila/rest-orc/test/app/fixtures"
	"google.golang.org/grpc/connectivity"
	"net/http/httptest"
	"strings"
	"testing"
)

func effectivePermissionsRoutes(t *testing.T) {
	a := newApplication(t, fixtures.ValidConfig())
	found := map[string]int{}
	for _, r := range a.HTTPServer.GetRoutes(true) {
		if strings.Contains(r.Path, "effective-permissions") {
			if (r.Method != "GET" && r.Method != "HEAD") || (r.Path != "/api/v1/me/effective-permissions" && r.Path != "/api/v1/users/:user_id/effective-permissions") {
				t.Fatal("unexpected route", r.Method, r.Path)
			}
			found[r.Method+" "+r.Path]++
		}
	}
	if len(found) != 4 {
		t.Fatal(found)
	}
	for _, n := range found {
		if n != 1 {
			t.Fatal("duplicate route", found)
		}
	}
	for _, path := range []string{"/api/v1/me/effective-permissions", "/api/v1/ME/EFFECTIVE-PERMISSIONS/", "/api/v1/users/bad/effective-permissions", "/api/v1/users/me/effective-permissions", "/api/v1/users/2147483648/effective-permissions"} {
		for _, mode := range []string{"missing bearer", "cookie only", "preflight", "denied origin"} {
			req := httptest.NewRequest("GET", path, strings.NewReader("{"))
			want := 401
			switch mode {
			case "cookie only":
				req.Header.Set("Cookie", "__Secure-refresh=forged")
			case "preflight":
				req.Method = "OPTIONS"
				req.Header.Set("Origin", "https://app.example.test")
				req.Header.Set("Access-Control-Request-Method", "GET")
				want = 204
			case "denied origin":
				req.Header.Set("Origin", "https://evil.test")
				want = 403
			}
			res, err := a.HTTPServer.Test(req)
			body := readResponseBody(t, res, err)
			if res.StatusCode != want || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
				t.Fatal(path, mode, res.StatusCode, body)
			}
		}
	}
	for _, path := range []string{"/me/effective-permissions", "/users/23/effective-permissions", "/api/v1/me/permissions", "/api/v1/effective-permissions"} {
		res, err := a.HTTPServer.Test(httptest.NewRequest("GET", path, nil))
		readResponseBody(t, res, err)
		if res.StatusCode == 200 {
			t.Fatal("alias", path)
		}
	}
	if a.AuthConnection.Connection().(interface{ GetState() connectivity.State }).GetState() != connectivity.Idle {
		t.Fatal("early dispatch")
	}
}
