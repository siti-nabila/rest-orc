package test_scenarios

import (
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/siti-nabila/rest-orc/test/app/fixtures"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"google.golang.org/grpc/connectivity"
)

func iamRouteInventory(t *testing.T) {
	a := newApplication(t, fixtures.ValidConfig())
	res, err := a.HTTPServer.Test(httptest.NewRequest("GET", "/livez", nil))
	readResponseBody(t, res, err)
	if res.StatusCode != 200 {
		t.Fatal("liveness did not initialize routing")
	}
	want := map[string]int{"GET /livez": 1, "HEAD /livez": 1}
	for _, op := range shared.IAMOperations() {
		want[op.Method+" "+op.Path]++
		if op.Method == "GET" {
			// Fiber materializes implicit HEAD routes when routing initializes.
			want["HEAD "+op.Path]++
		}
	}
	got := map[string]int{}
	for _, route := range a.HTTPServer.GetRoutes(true) {
		got[route.Method+" "+route.Path]++
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("complete route inventory mismatch: got %v; want %v", got, want)
	}
	if a.AuthConnection.Connection().(interface{ GetState() connectivity.State }).GetState() != connectivity.Idle {
		t.Fatal("liveness dispatched an RPC")
	}
}
