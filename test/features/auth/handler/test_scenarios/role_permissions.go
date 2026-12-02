package test_scenarios

import (
	"net/http/httptest"
	"testing"

	authhandler "github.com/siti-nabila/rest-orc/internal/features/auth/handler"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func RolePermissionReplacementCacheScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "role permissions no-store custom prefix malformed target and exact descendant scope", Run: rolePermissionReplacementCache}}
}
func rolePermissionReplacementCache(t *testing.T) {
	app, _ := testutils.NewHTTPApp()
	app.Use(authhandler.LifecycleNoStore("/edge/v9"))
	for _, path := range []string{"/edge/v9/roles/10/permissions", "/edge/v9/ROLES/bad/PERMISSIONS/", "/edge/v9/roles/2147483648/permissions", "/edge/v9/roles/10/permissions/extra", "/edge/v9/roles/10/permission", "/edge/v9/users", "/api/v1/roles/10/permissions"} {
		for _, method := range []string{"PUT", "OPTIONS"} {
			res, err := app.Test(httptest.NewRequest(method, path, nil))
			testutils.ResponseBody(t, res, err)
			want := ""
			if path == "/edge/v9/roles/10/permissions" || path == "/edge/v9/ROLES/bad/PERMISSIONS/" || path == "/edge/v9/roles/2147483648/permissions" {
				want = "no-store"
			}
			if res.Header.Get("Cache-Control") != want || len(res.Cookies()) != 0 {
				t.Fatal(path, method, res.Header)
			}
		}
	}
}
