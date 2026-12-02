package test_scenarios

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/handler"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type usecase func(context.Context, domain.Actor, domain.Input) (domain.Decision, error)

func (f usecase) Execute(c context.Context, a domain.Actor, i domain.Input) (domain.Decision, error) {
	return f(c, a, i)
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "self sources original context false true envelope and standalone browser boundary", Run: read}}
}
func read(t *testing.T) {
	for _, mode := range []string{"false", "true", "HEAD", "missing principal", "zero principal", "forbidden", "duplicate", "encoded duplicate", "missing selector", "forged body", "empty body"} {
		t.Run(mode, func(t *testing.T) {
			app, writer := testutils.NewHTTPApp()
			parent, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls, authCalls := 0, 0
			principal := requestauth.Principal{ID: 17, Permissions: map[string]bool{"clm.doc.read": false}}
			if mode == "zero principal" {
				principal.ID = 0
			}
			app.Use(func(c fiber.Ctx) error {
				ctx := parent
				if mode != "missing principal" {
					ctx = requestauth.WithPrincipal(ctx, principal)
				}
				c.SetContext(ctx)
				return c.Next()
			})
			values := []string{" clm "}
			if mode == "duplicate" || mode == "encoded duplicate" {
				values = append(values, values[0])
			}
			expected := domain.Input{"application_code": values, "permission_code": {" clm.doc.read "}}
			if mode == "missing selector" {
				delete(expected, "permission_code")
			}
			evaluate := usecase(func(c context.Context, a domain.Actor, input domain.Input) (domain.Decision, error) {
				calls++
				if c.Done() != parent.Done() || a.UserID != 17 || !reflect.DeepEqual(input, expected) {
					t.Fatal(a, input)
				}
				if mode == "forbidden" {
					return domain.Decision{}, common.ErrForbidden
				}
				q, e := domain.ParseQuery(input)
				if e != nil {
					return domain.Decision{}, e
				}
				if q.ApplicationCode != "clm" || q.PermissionCode != "clm.doc.read" {
					t.Fatal(q)
				}
				var b struct{ Data domain.Decision }
				_ = json.Unmarshal([]byte(fixtures.AccessDecisionBody), &b)
				if mode == "true" {
					b.Data.Allowed = true
					b.Data.Reason = domain.ReasonAllowed
				}
				return b.Data, nil
			})
			if _, e := handler.New(nil, writer); e == nil {
				t.Fatal("niluc")
			}
			if _, e := handler.New(evaluate, nil); e == nil {
				t.Fatal("nilwriter")
			}
			h, _ := handler.New(evaluate, writer)
			h.RegisterRoutes(app.Group("/me", func(c fiber.Ctx) error { authCalls++; return c.Next() }))
			path := "/me/access-evaluation?application_code=%20clm%20&permission_code=%20clm.doc.read%20&user_id=99&sid=forged&fields=private"
			if mode == "duplicate" {
				path += "&application_code=%20clm%20"
			}
			if mode == "encoded duplicate" {
				path += "&application%5fcode=%20clm%20"
			}
			if mode == "missing selector" {
				path = strings.Replace(path, "&permission_code=%20clm.doc.read%20", "", 1)
			}
			body := "{"
			if mode == "empty body" {
				body = ""
			}
			if mode == "forged body" {
				body = `{"application_code":"iam","permission_code":"iam.user.read","user_id":99}`
			}
			method := "GET"
			if mode == "HEAD" {
				method = "HEAD"
			}
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header["Version"] = []string{"bad", "bad"}
			req.Header["Idempotency-Key"] = []string{"bad", "bad"}
			req.Header.Set("If-None-Match", "*")
			res, e := app.Test(req)
			raw := testutils.ResponseBody(t, res, e)
			want, n := 200, 1
			switch mode {
			case "missing principal", "zero principal":
				want, n = 401, 0
			case "forbidden":
				want = 403
			case "duplicate", "encoded duplicate", "missing selector":
				want = 400
			}
			if res.StatusCode != want || calls != n || authCalls != 1 || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
				t.Fatal(res.StatusCode, raw, calls, authCalls)
			}
			expectedBody := fixtures.AccessDecisionBody
			if mode == "true" {
				expectedBody = strings.Replace(expectedBody, `"allowed":false,"reason":"PERMISSION_MISSING"`, `"allowed":true,"reason":"ALLOWED"`, 1)
			}
			if want == 200 && mode != "HEAD" && raw != expectedBody {
				t.Fatal(raw)
			}
			if mode == "HEAD" && raw != "" {
				t.Fatal(raw)
			}
		})
	}
}
