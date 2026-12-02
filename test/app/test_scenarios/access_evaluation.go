package test_scenarios

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/siti-nabila/rest-orc/test/app/fixtures"
	"google.golang.org/grpc/connectivity"
)

func accessEvaluationRoutes(t *testing.T) {
	a := newApplication(t, fixtures.ValidConfig())
	if a.HTTPServer.Config().ReadBufferSize != 4096 {
		t.Fatal("HTTP buffer changed")
	}
	found := map[string]int{}
	for _, r := range a.HTTPServer.GetRoutes(true) {
		if strings.Contains(r.Path, "me/access-evaluation") {
			if (r.Method != "GET" && r.Method != "HEAD") || r.Path != "/api/v1/me/access-evaluation" {
				t.Fatal("unexpected route", r.Method, r.Path)
			}
			found[r.Method+" "+r.Path]++
		}
	}
	if len(found) != 2 {
		t.Fatal(found)
	}
	for _, n := range found {
		if n != 1 {
			t.Fatal("duplicate route", found)
		}
	}
	for _, path := range []string{"/api/v1/me/access-evaluation", "/api/v1/ME/ACCESS-EVALUATION/"} {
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
	for _, path := range []string{"/me/access-evaluation", "/api/v1/me/access-evaluation/23", "/api/v1/me/access-evaluation/options", "/api/v1/me/access-evaluation/search", "/api/v1/me/access-evaluation/export", "/api/v1/users/17/access-evaluation"} {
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
