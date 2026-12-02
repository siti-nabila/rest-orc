package test_scenarios

import (
	authhandler "github.com/siti-nabila/rest-orc/internal/features/auth/handler"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"net/http/httptest"
	"testing"
)

func EffectivePermissionsCacheScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "effective permission exact no-store custom prefix and descendant scope", Run: effectivePermissionsCache}}
}
func effectivePermissionsCache(t *testing.T) {
	app, _ := testutils.NewHTTPApp()
	app.Use(authhandler.LifecycleNoStore("/EDGE/v9"))
	for path, want := range map[string]string{
		"/edge/v9/me/effective-permissions": "no-store", "/edge/v9/ME/EFFECTIVE-PERMISSIONS/": "no-store", "/edge/v9/users/bad/effective-permissions": "no-store", "/edge/v9/users/2147483648/effective-permissions/": "no-store",
		"/edge/v9/me/effective-permissions/extra": "", "/edge/v9/users/23/effective-permissions/extra": "", "/edge/v9/users/23/permissions": "", "/edge/v9/users": "", "/api/v1/me/effective-permissions": "",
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
