package test_scenarios

import (
	"net/http/httptest"
	"testing"

	authhandler "github.com/siti-nabila/rest-orc/internal/features/auth/handler"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func AccessEvaluationCacheScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "access evaluation exact no-store custom prefix and descendant scope", Run: accessEvaluationCache}}
}
func accessEvaluationCache(t *testing.T) {
	app, _ := testutils.NewHTTPApp()
	app.Use(authhandler.LifecycleNoStore("/EDGE/v9"))
	for path, want := range map[string]string{
		"/edge/v9/me/access-evaluation": "no-store", "/edge/v9/ME/ACCESS-EVALUATION/": "no-store", "/edge/v9/me/access-evaluation//": "no-store",
		"/edge/v9/me/access-evaluation/23": "", "/edge/v9/me/access-evaluation/options": "", "/edge/v9/users/17/access-evaluation": "", "/api/v1/me/access-evaluation": "", "/edge/v9/users": "",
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
