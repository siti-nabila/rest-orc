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
	"github.com/siti-nabila/rest-orc/internal/features/users/domain"
	handler "github.com/siti-nabila/rest-orc/internal/features/users/handler"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type myEffectiveUseCase func(context.Context, domain.EffectivePermissionsActor, domain.EffectivePermissionsInput) (domain.EffectivePermissions, error)

func (f myEffectiveUseCase) Execute(c context.Context, a domain.EffectivePermissionsActor, i domain.EffectivePermissionsInput) (domain.EffectivePermissions, error) {
	return f(c, a, i)
}

type userEffectiveUseCase func(context.Context, domain.EffectivePermissionsActor, domain.UserEffectivePermissionsRequest) (domain.EffectivePermissions, error)

func (f userEffectiveUseCase) Execute(c context.Context, a domain.EffectivePermissionsActor, r domain.UserEffectivePermissionsRequest) (domain.EffectivePermissions, error) {
	return f(c, a, r)
}
func EffectivePermissionsScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "effective handlers exact sources context envelope and standalone browser behavior", Run: effectiveHandlers}}
}

func effectiveHandlers(t *testing.T) {
	for _, self := range []bool{true, false} {
		for _, mode := range []string{"success", "missing principal", "zero principal", "forbidden", "invalid filter", "duplicate", "empty body", "forged body"} {
			t.Run(map[bool]string{true: "self", false: "target"}[self]+"/"+mode, func(t *testing.T) {
				app, writer := testutils.NewHTTPApp()
				calls := 0
				parent, cancel := context.WithCancel(context.Background())
				defer cancel()
				principal := requestauth.Principal{ID: 17, Permissions: map[string]bool{domain.UserReadPermission: true}}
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
				wantValues := []string{" sales "}
				if mode == "duplicate" {
					wantValues = []string{"sales", "sales"}
				}
				if mode == "invalid filter" {
					wantValues = []string{"Sales"}
				}
				run := func(c context.Context, a domain.EffectivePermissionsActor, input domain.EffectivePermissionsInput) (domain.EffectivePermissions, error) {
					calls++
					if c.Done() != parent.Done() || a.UserID != 17 || !a.Permissions[domain.UserReadPermission] || !reflect.DeepEqual(input, domain.EffectivePermissionsInput{"application_code": wantValues}) {
						t.Fatal(a, input)
					}
					if mode == "forbidden" {
						return domain.EffectivePermissions{}, common.ErrForbidden
					}
					q, err := domain.ParseEffectivePermissionsQuery(input)
					if err != nil {
						return domain.EffectivePermissions{}, err
					}
					if q.ApplicationCode != "sales" {
						t.Fatal(q)
					}
					var envelope struct{ Data domain.EffectivePermissions }
					if err := json.Unmarshal([]byte(fixtures.EffectivePermissionsBody), &envelope); err != nil {
						t.Fatal(err)
					}
					return envelope.Data, nil
				}
				s := myEffectiveUseCase(func(c context.Context, a domain.EffectivePermissionsActor, i domain.EffectivePermissionsInput) (domain.EffectivePermissions, error) {
					if !self {
						t.Fatal("wrong self")
					}
					return run(c, a, i)
				})
				u := userEffectiveUseCase(func(c context.Context, a domain.EffectivePermissionsActor, r domain.UserEffectivePermissionsRequest) (domain.EffectivePermissions, error) {
					if self || r.UserID != "00023" {
						t.Fatal(r)
					}
					return run(c, a, r.Input)
				})
				for _, tc := range []struct {
					s handler.MyEffectivePermissionsUseCase
					u handler.UserEffectivePermissionsUseCase
				}{{nil, u}, {s, nil}} {
					if _, err := handler.NewEffectivePermissions(tc.s, tc.u, writer); err == nil {
						t.Fatal("nil usecase")
					}
				}
				if _, err := handler.NewEffectivePermissions(s, u, nil); err == nil {
					t.Fatal("nil writer")
				}
				h, _ := handler.NewEffectivePermissions(s, u, writer)
				h.RegisterSelfRoutes(app.Group("/me"))
				h.RegisterTargetRoutes(app, func(c fiber.Ctx) error { return c.Next() })
				path := "/users/00023/effective-permissions"
				if self {
					path = "/me/effective-permissions"
				}
				path += "?application_code=%20sales%20&user_id=99&fields=password"
				if mode == "duplicate" {
					path = strings.Replace(path, "application_code=%20sales%20", "application_code=sales&application_code=sales", 1)
				}
				if mode == "invalid filter" {
					path = strings.Replace(path, "%20sales%20", "Sales", 1)
				}
				body := "{"
				if mode == "empty body" {
					body = ""
				}
				if mode == "forged body" {
					body = `{"user_id":99,"application_code":"iam","permissions":{"iam.user.read":true}}`
				}
				req := httptest.NewRequest("GET", path, strings.NewReader(body))
				req.Header["Version"] = []string{"bad", "duplicate"}
				req.Header["Idempotency-Key"] = []string{"é", "duplicate"}
				res, err := app.Test(req)
				raw := testutils.ResponseBody(t, res, err)
				want := 200
				wantCalls := 1
				switch mode {
				case "missing principal", "zero principal":
					want = 401
					wantCalls = 0
				case "forbidden":
					want = 403
				case "invalid filter", "duplicate":
					want = 400
				}
				if res.StatusCode != want || calls != wantCalls || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
					t.Fatal(res.StatusCode, raw, calls)
				}
				if want == 200 && raw != fixtures.EffectivePermissionsBody {
					t.Fatal(raw)
				}
			})
		}
	}
}
