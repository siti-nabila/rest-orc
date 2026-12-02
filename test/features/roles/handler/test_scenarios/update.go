package test_scenarios

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/internal/features/roles/handler"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type updateUC func(context.Context, domain.Actor, domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error)

func (u updateUC) Execute(c context.Context, a domain.Actor, r domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error) {
	return u(c, a, r)
}
func UpdateScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "update standalone parsing header sources presence context and cache", Run: updateHandler}}
}
func updateHandler(t *testing.T) {
	for _, mode := range []string{"success", "unknown state", "absent description", "null description", "empty description", "semantic validation deferred", "missing principal", "zero principal", "failure", "no key", "duplicate key", "comma key", "internal spaces", "edge OWS", "blank key", "long key", "missing version", "repeated version", "zero version", "wrong name type", "wrong description type", "invalid UTF8", "empty body", "null root", "array root", "scalar root", "malformed", "bad target"} {
		t.Run(mode, func(t *testing.T) {
			app, w := testutils.NewHTTPApp()
			calls := 0
			var original context.Context
			uc := updateUC(func(c context.Context, a domain.Actor, r domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error) {
				calls++
				if c != original || a.UserID != 7 || !a.MustChangePassword || !a.Permissions[domain.UpdatePermission] || r.RoleID != 10 || r.Version != 9007199254740993 {
					t.Fatal(a, r)
				}
				if mode == "no key" {
					if r.IdempotencyKey != nil {
						t.Fatal(r)
					}
				} else {
					key := "key,  1"
					if mode == "comma key" {
						key = "one,two"
					}
					if r.IdempotencyKey == nil || *r.IdempotencyKey != key {
						t.Fatal(r)
					}
				}
				if mode == "failure" {
					return domain.UpdateRoleResponse{}, common.ErrForbidden
				}
				if mode == "semantic validation deferred" {
					if r.Body.Name != nil || r.Body.Description != nil {
						t.Fatal(r)
					}
				} else if r.Body.Name == nil || *r.Body.Name != " 审核员 " {
					t.Fatal(r)
				}
				if (mode == "absent description" || mode == "null description") && r.Body.Description != nil {
					t.Fatal("invented presence")
				}
				if mode == "empty description" && (r.Body.Description == nil || *r.Body.Description != "") {
					t.Fatal(r)
				}
				return domain.UpdateRoleResponse{Role: domain.Role{ID: 10}}, nil
			})
			if _, err := handler.NewRoleUpdate(nil, w); err == nil {
				t.Fatal("nil usecase")
			}
			if _, err := handler.NewRoleUpdate(uc, nil); err == nil {
				t.Fatal("nil writer")
			}
			h, _ := handler.NewRoleUpdate(uc, w)
			h.RegisterRoutes(app, func(c fiber.Ctx) error {
				if mode != "missing principal" {
					id := uint64(7)
					if mode == "zero principal" {
						id = 0
					}
					original = requestauth.WithPrincipal(c.Context(), requestauth.Principal{ID: id, MustChangePassword: true, Permissions: map[string]bool{domain.UpdatePermission: true}})
					c.SetContext(original)
				}
				return c.Next()
			})
			body := shared.RoleUpdateBody
			want, n := 200, 1
			path := "/roles/00010?role_id=99&name=forged&version=1&idempotency_key=forged"
			switch mode {
			case "unknown state":
				body = strings.TrimSuffix(body, "}") + `,"field_mask":{},"id":[],"role_id":99,"role_code":false,"code":{},"application_code":1,"status":[],"is_system":true,"permission_codes":{},"permissions":false,"version":[],"expected_role_version":0,"reason":{},"changed":true,"idempotency_key":null}`
			case "absent description":
				body = `{"name":" 审核员 "}`
			case "null description":
				body = `{"name":" 审核员 ","description":null}`
			case "empty description":
				body = `{"name":" 审核员 ","description":""}`
			case "semantic validation deferred":
				body = `{}`
			case "missing principal", "zero principal":
				want, n = 401, 0
			case "failure":
				want = 403
			case "duplicate key", "blank key", "long key", "missing version", "repeated version", "zero version":
				want, n = 400, 0
			case "wrong name type":
				body = `{"name":5}`
				want, n = 400, 0
			case "wrong description type":
				body = `{"description":false}`
				want, n = 400, 0
			case "invalid UTF8":
				body = "{\"name\":\"" + string([]byte{255}) + "\"}"
				want, n = 400, 0
			case "empty body":
				body = ""
				want, n = 400, 0
			case "null root":
				body = "null"
				want, n = 400, 0
			case "array root":
				body = "[]"
				want, n = 400, 0
			case "scalar root":
				body = `"x"`
				want, n = 400, 0
			case "malformed":
				body = "{"
				want, n = 400, 0
			case "bad target":
				path = "/roles/options"
				want, n = 400, 0
			}
			req := httptest.NewRequest("PATCH", path, strings.NewReader(body))
			req.Header.Set("Version", "09007199254740993")
			req.Header.Set("Idempotency-Key", "key,  1")
			switch mode {
			case "no key":
				req.Header.Del("Idempotency-Key")
			case "duplicate key":
				req.Header["Idempotency-Key"] = []string{"k", "k"}
			case "comma key":
				req.Header.Set("Idempotency-Key", "one,two")
			case "edge OWS":
				req.Header.Set("Idempotency-Key", " key,  1 ")
			case "blank key":
				req.Header.Set("Idempotency-Key", " ")
			case "long key":
				req.Header.Set("Idempotency-Key", strings.Repeat("k", 201))
			case "missing version":
				req.Header.Del("Version")
			case "repeated version":
				req.Header["Version"] = []string{"1", "1"}
			case "zero version":
				req.Header.Set("Version", "0")
			}
			res, err := app.Test(req)
			raw := testutils.ResponseBody(t, res, err)
			if res.StatusCode != want || calls != n || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(mode, res.StatusCode, want, calls, raw)
			}
			if want == 200 {
				var env struct{ Data map[string]json.RawMessage }
				_ = json.Unmarshal([]byte(raw), &env)
				if len(env.Data) != 2 || string(env.Data["changed"]) != "false" || !strings.Contains(raw, `"message":"Role updated successfully."`) {
					t.Fatal(raw)
				}
			}
		})
	}
}
