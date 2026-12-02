package test_scenarios

import (
	"net/http/httptest"
	"testing"

	authhandler "github.com/siti-nabila/rest-orc/internal/features/auth/handler"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func AuditCacheScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "audit collection exact no-store custom prefix and descendant scope", Run: auditCache}}
}
func auditCache(t *testing.T) {
	app, _ := testutils.NewHTTPApp()
	app.Use(authhandler.LifecycleNoStore("/EDGE/v9"))
	for path, want := range map[string]string{
		"/edge/v9/audit-logs": "no-store", "/edge/v9/AUDIT-LOGS/": "no-store", "/edge/v9/audit-logs//": "no-store",
		"/edge/v9/audit-logs/23": "", "/edge/v9/audit-logs/options": "", "/edge/v9/me/audit-logs": "", "/api/v1/audit-logs": "", "/edge/v9/users": "",
	} {
		for _, method := range []string{"GET", "HEAD", "OPTIONS"} {
			res, err := app.Test(httptest.NewRequest(method, path, nil))
			testutils.ResponseBody(t, res, err)
			if res.Header.Get("Cache-Control") != want || len(res.Cookies()) != 0 {
				t.Fatal(path, method, res.Header)
			}
		}
	}
}
