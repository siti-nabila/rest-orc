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

type creationUC func(context.Context, domain.Actor, domain.CreateRoleRequest) (domain.Detail, error)

func (u creationUC) Execute(c context.Context, a domain.Actor, r domain.CreateRoleRequest) (domain.Detail, error) {
	return u(c, a, r)
}
func CreationScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "role creation HTTP parsing known fields header sources standalone cache and no cookies", Run: creationHandler}}
}

func creationHandler(t *testing.T) {
	for _, mode := range []string{"success", "unknown state", "absent description", "null description", "null permissions", "empty permissions", "semantic validation deferred", "missing principal", "zero principal", "failure", "no key", "duplicate key", "comma key", "internal spaces", "blank key", "long key", "wrong name type", "wrong permissions type", "wrong permission element", "wrong description type", "invalid UTF8", "empty body", "null root", "array root", "scalar root", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			app, w := testutils.NewHTTPApp()
			calls := 0
			var original context.Context
			uc := creationUC(func(c context.Context, a domain.Actor, r domain.CreateRoleRequest) (domain.Detail, error) {
				calls++
				if c != original || a.UserID != 17 || !a.MustChangePassword || !a.Permissions[domain.CreatePermission] {
					t.Fatal(a)
				}
				// net/http serializes edge OWS before Fiber receives the parsed header.
				key := "key, 1"
				if mode == "comma key" {
					key = "one,two"
				}
				if mode == "internal spaces" {
					key = "key,  1"
				}
				if r.IdempotencyKey != key {
					t.Fatal(r.IdempotencyKey)
				}
				if mode == "failure" {
					return domain.Detail{}, common.ErrForbidden
				}
				if mode == "semantic validation deferred" {
					if r.Body.Name != nil {
						t.Fatal(r)
					}
				} else if r.Body.Name == nil || *r.Body.Name != " 审核员 " || *r.Body.ApplicationCode != " clm " || *r.Body.Code != " clm.reviewer " {
					t.Fatal(r)
				}
				if (mode == "absent description" || mode == "null description") && r.Body.Description != nil {
					t.Fatal("invented presence")
				}
				return domain.Detail{Role: domain.Role{ID: 10, ApplicationID: 5, ApplicationCode: "clm", Code: "clm.reviewer", Name: "审核员", Status: "ACTIVE", Version: "1", RoleCode: 3}, Permissions: []domain.Permission{}}, nil
			})
			if _, err := handler.NewRoleCreation(nil, w); err == nil {
				t.Fatal("nil usecase")
			}
			if _, err := handler.NewRoleCreation(uc, nil); err == nil {
				t.Fatal("nil writer")
			}
			h, _ := handler.NewRoleCreation(uc, w)
			h.RegisterRoutes(app, func(c fiber.Ctx) error {
				if mode != "missing principal" {
					id := uint64(17)
					if mode == "zero principal" {
						id = 0
					}
					original = requestauth.WithPrincipal(c.Context(), requestauth.Principal{ID: id, MustChangePassword: true, Permissions: map[string]bool{domain.CreatePermission: true}})
					c.SetContext(original)
				}
				return c.Next()
			})
			body := shared.RoleCreationBody
			want, n := 200, 1
			switch mode {
			case "unknown state":
				body = strings.TrimSuffix(body, "}") + `,"status":[],"is_system":true,"role_code":999,"application_id":1,"version":{},"reason":{},"permissions":false,"idempotency_key":"forged"}`
			case "absent description":
				body = strings.Replace(body, `"description":" \t ",`, "", 1)
			case "null description":
				body = strings.Replace(body, `"description":" \t "`, `"description":null`, 1)
			case "null permissions":
				body = `{"application_code":" clm ","code":" clm.reviewer ","name":" 审核员 ","permission_codes":null}`
			case "empty permissions":
				body = `{"application_code":" clm ","code":" clm.reviewer ","name":" 审核员 ","permission_codes":[]}`
			case "semantic validation deferred":
				body = `{}`
			case "missing principal", "zero principal":
				want, n = 401, 0
			case "failure":
				want = 403
			case "no key", "duplicate key", "blank key", "long key":
				want, n = 400, 0
			case "wrong name type":
				body = `{"name":5}`
				want, n = 400, 0
			case "wrong permissions type":
				body = `{"permission_codes":{}}`
				want, n = 400, 0
			case "wrong permission element":
				body = `{"permission_codes":[5]}`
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
				body = "true"
				want, n = 400, 0
			case "malformed":
				body = "{"
				want, n = 400, 0
			}
			req := httptest.NewRequest("POST", "/roles?application_code=iam&code=iam.forged&idempotency_key=forged", strings.NewReader(body))
			req.Header["Idempotency-Key"] = []string{" key, 1 "}
			req.Header["Version"] = []string{"bad", "bad"}
			req.Header.Set("Content-Type", "text/plain")
			switch mode {
			case "no key":
				req.Header.Del("Idempotency-Key")
			case "duplicate key":
				req.Header["Idempotency-Key"] = []string{"k", "k"}
			case "comma key":
				req.Header.Set("Idempotency-Key", "one,two")
			case "internal spaces":
				req.Header.Set("Idempotency-Key", " key,  1 ")
			case "blank key":
				req.Header.Set("Idempotency-Key", " ")
			case "long key":
				req.Header.Set("Idempotency-Key", strings.Repeat("k", 201))
			}
			res, err := app.Test(req)
			text := testutils.ResponseBody(t, res, err)
			if res.StatusCode != want || calls != n || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.StatusCode, calls, text)
			}
			if want == 200 {
				var env struct {
					Code, Message string
					Data          map[string]json.RawMessage
				}
				_ = json.Unmarshal([]byte(text), &env)
				if env.Code != "SS" || env.Message != "Role created successfully." || len(env.Data) != 2 || string(env.Data["permissions"]) != "[]" || !strings.Contains(string(env.Data["role"]), `"version":"1"`) {
					t.Fatal(text)
				}
			}
		})
	}
}
