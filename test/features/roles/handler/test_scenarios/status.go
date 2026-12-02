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

type statusUC func(context.Context, domain.Actor, domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error)

func (u statusUC) Execute(c context.Context, a domain.Actor, r domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error) {
	return u(c, a, r)
}
func StatusScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "status standalone header parsing sources JSON presence context and cache", Run: statusHandler}}
}
func statusHandler(t *testing.T) {
	for _, mode := range []string{"success", "unknown fields", "semantic validation deferred", "null fields", "empty reason", "missing principal", "zero principal", "failure", "no key", "duplicate key", "comma key", "edge OWS", "blank key", "long key", "missing version", "duplicate version", "zero version", "bad status type", "bad reason type", "invalid UTF8", "empty body", "null root", "array root", "scalar root", "malformed", "bad target"} {
		t.Run(mode, func(t *testing.T) {
			app, w := testutils.NewHTTPApp()
			calls := 0
			var original context.Context
			uc := statusUC(func(c context.Context, a domain.Actor, r domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error) {
				calls++
				if c != original || a.UserID != 7 || !a.MustChangePassword || !a.Permissions[domain.UpdatePermission] || r.RoleID != 10 || r.Version != 9007199254740993 {
					t.Fatal(a, r)
				}
				key := "key,  1"
				if mode == "comma key" {
					key = "one,two"
				}
				if r.IdempotencyKey != key {
					t.Fatal(r)
				}
				if mode == "failure" {
					return domain.ChangeRoleStatusResponse{}, common.ErrForbidden
				}
				if mode == "semantic validation deferred" || mode == "null fields" {
					if r.Status != nil || r.Reason != nil {
						t.Fatal(r)
					}
				} else {
					if r.Status == nil || *r.Status != "DISABLED" || r.Reason == nil {
						t.Fatal(r)
					}
					if mode == "empty reason" {
						if *r.Reason != "" {
							t.Fatal(r)
						}
					} else if *r.Reason != " 暂停审核员 \t " {
						t.Fatal(r)
					}
				}
				return domain.ChangeRoleStatusResponse{RoleID: 10, Status: "DISABLED", Version: "9007199254740993"}, nil
			})
			if _, err := handler.NewRoleStatus(nil, w); err == nil {
				t.Fatal("nil usecase")
			}
			if _, err := handler.NewRoleStatus(uc, nil); err == nil {
				t.Fatal("nil writer")
			}
			h, _ := handler.NewRoleStatus(uc, w)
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
			body := shared.RoleStatusBody
			path := "/roles/00010/status?role_id=99&status=ACTIVE&reason=forged&version=1&idempotency_key=forged"
			want, n := 200, 1
			switch mode {
			case "unknown fields":
				body = strings.TrimSuffix(body, "}") + `,"name":[],"description":false,"id":{},"role_id":99,"code":[],"application_code":{},"is_system":true,"permissions":[],"permission_codes":{},"field_mask":false,"version":[],"expected_role_version":0,"idempotency_key":{},"changed":true}`
			case "semantic validation deferred":
				body = `{}`
			case "null fields":
				body = `{"status":null,"reason":null}`
			case "empty reason":
				body = `{"status":"DISABLED","reason":""}`
			case "missing principal", "zero principal":
				want, n = 401, 0
			case "failure":
				want = 403
			case "no key", "duplicate key", "blank key", "long key", "missing version", "duplicate version", "zero version":
				want, n = 400, 0
			case "bad status type":
				body = `{"status":false}`
				want, n = 400, 0
			case "bad reason type":
				body = `{"reason":{}}`
				want, n = 400, 0
			case "invalid UTF8":
				body = "{\"reason\":\"" + string([]byte{255}) + "\"}"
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
				path = "/roles/options/status"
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
			case "duplicate version":
				req.Header["Version"] = []string{"1", "1"}
			case "zero version":
				req.Header.Set("Version", "0")
			}
			res, err := app.Test(req)
			raw := testutils.ResponseBody(t, res, err)
			if res.StatusCode != want || calls != n || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
				t.Fatal(mode, res.StatusCode, want, calls, raw)
			}
			if want == 200 {
				var env struct{ Data map[string]json.RawMessage }
				_ = json.Unmarshal([]byte(raw), &env)
				if len(env.Data) != 4 || string(env.Data["changed"]) != "false" || !strings.Contains(raw, `"message":"Role status changed successfully."`) {
					t.Fatal(raw)
				}
			}
		})
	}
}
