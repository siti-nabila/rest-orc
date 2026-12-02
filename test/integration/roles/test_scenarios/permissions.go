package test_scenarios

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	roleerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/role"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	grpcfixtures "github.com/siti-nabila/rest-orc/test/client/grpcclient/fixtures"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/emptypb"
)

func newReplacementApp(t *testing.T, user authservice.Service, sdk authservice.RolePermissionReplacementService, before ...fiber.Handler) *fiber.App {
	t.Helper()
	tr, err := grpcclient.New(grpcfixtures.ValidConfig())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tr.Close(); err != nil {
			t.Error(err)
		}
	})
	roles := &clientmocks.RoleCatalogService{List: func(context.Context, *rolev1.ListRolesRequest) (*rolev1.ListRolesResponse, error) {
		return shared.RoleList(), nil
	}, Get: func(context.Context, *rolev1.GetRoleRequest) (*rolev1.GetRoleResponse, error) {
		return shared.RoleDetail(), nil
	}}
	creator := &clientmocks.RoleCreationService{Create: func(_ context.Context, r *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
		return shared.CreatedRole(r), nil
	}}
	updater := &clientmocks.RoleUpdateService{Update: func(_ context.Context, r *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
		return shared.UpdatedRole(r), nil
	}}
	status := &clientmocks.RoleStatusService{Change: func(_ context.Context, r *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
		return shared.RoleStatusResult(r), nil
	}}
	c, err := authservice.NewWithRolePermissionReplacementService(tr, user, &clientmocks.ProfileService{}, &clientmocks.PasswordService{}, &clientmocks.SessionService{}, &clientmocks.SelfSessionService{}, &clientmocks.AdminSessionService{}, &clientmocks.UserDetailService{}, &clientmocks.UserStatusService{}, &clientmocks.UserProfileService{}, &clientmocks.UserCreationService{}, roles, &clientmocks.UserRoleManagementService{}, &clientmocks.ApplicationCatalogService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.PermissionCatalogService{}, creator, updater, status, sdk)
	if err != nil {
		t.Fatal(err)
	}
	return shared.NewApp(t, c, before...)
}
func replacementRequest(body string) *http.Request {
	r := httptest.NewRequest("PUT", "/api/v1/roles/00010/permissions?role_id=99&permission_codes=forged&reason=forged&version=1&idempotency_key=forged", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer replacement-owner")
	r.Header.Set("Version", "9007199254740993")
	r.Header.Set("Idempotency-Key", "key,  1")
	r.Header.Set(locale.HTTPHeader, "id-ID")
	return r
}
func PermissionReplacementScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "replacement HTTP intent exact authority browser and result boundaries", Run: replacementOutcomes}, {Name: "replacement independent role route grants and preconditions", Run: replacementRouteAuthority}, {Name: "replacement original replay canonical intent and independent scope", Run: replacementReplay}, {Name: "replacement safe localized errors", Run: replacementErrors}}
}
func replacementOutcomes(t *testing.T) {
	for _, mode := range []string{"success", "no-op", "replay", "clear object", "clear null codes", "clear array", "unknown fields", "absent set", "null set", "absent reason", "null reason", "null element", "invalid code", "invalid reason", "wrong set type", "missing key", "missing version", "missing bearer", "cookie only", "Me failure", "invalid Me", "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "create only", "update only", "permission catalog only", "selected only", "nil response", "wrong target", "wrong set", "bad version", "preflight", "denied origin", "allowed origin", "GET alias", "POST alias", "PATCH alias", "DELETE alias", "unversioned", "action alias", "self alias", "bad target"} {
		t.Run(mode, func(t *testing.T) {
			calls := []string{}
			md := metadata.Pairs("authorization", "Bearer parent", "version", "old", "idempotency-key", "old", "x-request-id", "replacement-http")
			parent := metadata.NewOutgoingContext(context.Background(), md)
			user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
				calls = append(calls, "Me")
				if mode == "Me failure" {
					return nil, common.ErrUnauthorized
				}
				u := shared.MeUserData()
				u.RoleCodes = nil
				u.RoleNames = nil
				u.Permissions = map[string]bool{domain.PermissionUpdatePermission: true}
				switch mode {
				case "invalid Me":
					u.Id = 0
				case "restricted":
					u.MustChangePassword = true
				case "missing grant":
					u.Permissions = nil
				case "false grant":
					u.Permissions[domain.PermissionUpdatePermission] = false
				case "wildcard":
					u.Permissions = map[string]bool{"iam.role.*": true}
				case "prefix":
					u.Permissions = map[string]bool{"iam.role.permission": true}
				case "admin only":
					u.Permissions = nil
					u.RoleCodes = []int32{2}
					u.RoleNames = []string{"admin"}
				case "read only":
					u.Permissions = map[string]bool{domain.ReadPermission: true}
				case "create only":
					u.Permissions = map[string]bool{domain.CreatePermission: true}
				case "update only":
					u.Permissions = map[string]bool{domain.UpdatePermission: true}
				case "permission catalog only":
					u.Permissions = map[string]bool{"iam.permission.read": true}
				case "selected only":
					u.Permissions = map[string]bool{"clm.contract.read": true}
				}
				return u, nil
			}}
			sdk := &clientmocks.RolePermissionReplacementService{Replace: func(c context.Context, r *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
				calls = append(calls, "ReplaceRolePermissions")
				actual, _ := metadata.FromOutgoingContext(c)
				if !reflect.DeepEqual(actual.Get("idempotency-key"), []string{"key,  1"}) || len(actual.Get("version")) != 0 || actual.Get("authorization")[0] != "Bearer replacement-owner" || actual.Get("x-request-id")[0] != "replacement-http" {
					t.Error(actual)
				}
				if r.RoleId != 10 || r.Permissions == nil || r.Reason != "调整审核权限" || r.ExpectedRoleVersion == nil || *r.ExpectedRoleVersion != 9007199254740993 {
					t.Error(r)
				}
				if strings.HasPrefix(mode, "clear") {
					if len(r.Permissions.Codes) != 0 {
						t.Error(r)
					}
				} else if !reflect.DeepEqual(r.Permissions.Codes, []string{"clm.contract.read"}) {
					t.Error(r)
				}
				out := shared.ReplacedRolePermissions(r)
				out.Changed = mode == "success"
				switch mode {
				case "nil response":
					return nil, nil
				case "wrong target":
					out.Role.Id++
				case "wrong set":
					out.Permissions = nil
				case "bad version":
					out.Role.Version = 0
				case "replay":
					out.Role.Version = 2
				}
				return out, nil
			}}
			app := newReplacementApp(t, user, sdk, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
			body := shared.RolePermissionReplacementBody
			want, n := 200, 2
			switch mode {
			case "clear object":
				body = `{"permissions":{},"reason":"调整审核权限"}`
			case "clear null codes":
				body = `{"permissions":{"codes":null},"reason":"调整审核权限"}`
			case "clear array":
				body = `{"permissions":{"codes":[]},"reason":"调整审核权限"}`
			case "unknown fields":
				body = strings.TrimSuffix(body, "}") + `,"name":[],"status":{},"role_id":99,"application_code":false,"permission_codes":{},"version":[],"idempotency_key":null}`
			case "absent set":
				body = `{"reason":"reason","permission_codes":[]}`
				want, n = 400, 1
			case "null set":
				body = `{"permissions":null,"reason":"reason"}`
				want, n = 400, 1
			case "absent reason":
				body = `{"permissions":{}}`
				want, n = 400, 1
			case "null reason":
				body = `{"permissions":{},"reason":null}`
				want, n = 400, 1
			case "null element":
				body = `{"permissions":{"codes":[null]},"reason":"reason"}`
				want, n = 400, 1
			case "invalid code":
				body = `{"permissions":{"codes":["CLM.bad"]},"reason":"reason"}`
				want, n = 400, 1
			case "invalid reason":
				body = `{"permissions":{},"reason":"ab"}`
				want, n = 400, 1
			case "wrong set type":
				body = `{"permissions":false}`
				want, n = 400, 1
			case "missing key", "missing version", "self alias", "bad target":
				want, n = 400, 1
			case "Me failure", "invalid Me":
				want, n = 401, 1
			case "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "create only", "update only", "permission catalog only", "selected only":
				want, n = 403, 1
				body = `{"permissions":null,"reason":""}`
			case "nil response", "wrong target", "wrong set", "bad version":
				want = 500
			case "missing bearer", "cookie only":
				want, n = 401, 0
			case "preflight":
				want, n = 204, 0
			case "denied origin":
				want, n = 403, 0
			case "GET alias", "POST alias", "PATCH alias", "DELETE alias":
				want, n = 500, 0
			case "unversioned", "action alias":
				want, n = 404, 0
			}
			req := replacementRequest(body)
			switch mode {
			case "missing key":
				req.Header.Del("Idempotency-Key")
			case "missing version":
				req.Header.Del("Version")
			case "missing bearer", "cookie only":
				req.Header.Del("Authorization")
				req.Header.Set("Cookie", "__Secure-refresh=forged")
			case "preflight":
				req.Method = "OPTIONS"
				req.Header.Set("Origin", shared.BrowserOrigin)
				req.Header.Set("Access-Control-Request-Method", "PUT")
				req.Header.Set("Access-Control-Request-Headers", "Version,Idempotency-Key")
			case "denied origin":
				req.Header.Set("Origin", "https://evil.test")
			case "allowed origin":
				req.Header.Set("Origin", shared.BrowserOrigin)
			case "GET alias":
				req.Method = "GET"
			case "POST alias":
				req.Method = "POST"
			case "PATCH alias":
				req.Method = "PATCH"
			case "DELETE alias":
				req.Method = "DELETE"
			case "unversioned":
				req.URL.Path = "/roles/10/permissions"
			case "action alias":
				req.URL.Path = "/api/v1/roles/10/permissions/replace"
			case "self alias":
				req.URL.Path = "/api/v1/roles/me/permissions"
			case "bad target":
				req.URL.Path = "/api/v1/roles/2147483648/permissions"
			}
			res, err := app.Test(req)
			raw := testutils.ResponseBody(t, res, err)
			if res.StatusCode != want || len(calls) != n || len(res.Cookies()) != 0 || strings.Contains(raw, "调整审核权限") {
				t.Fatal(mode, res.StatusCode, want, calls, raw)
			}
			if mode != "unversioned" && mode != "action alias" && res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.Header)
			}
			if n == 2 && !reflect.DeepEqual(calls, []string{"Me", "ReplaceRolePermissions"}) {
				t.Fatal(calls)
			}
			if want == 200 {
				var env struct{ Data map[string]json.RawMessage }
				_ = json.Unmarshal([]byte(raw), &env)
				if len(env.Data) != 3 || string(env.Data["changed"]) != map[bool]string{true: "true", false: "false"}[mode == "success"] || strings.HasPrefix(mode, "clear") && string(env.Data["permissions"]) != "[]" {
					t.Fatal(raw)
				}
			}
			if md.Get("idempotency-key")[0] != "old" || md.Get("authorization")[0] != "Bearer parent" {
				t.Fatal("parent changed")
			}
		})
	}
}

func replacementRouteAuthority(t *testing.T) {
	for _, grant := range []string{domain.ReadPermission, domain.CreatePermission, domain.UpdatePermission, domain.PermissionUpdatePermission} {
		for _, op := range []struct {
			method, path, body, grant string
			key                       bool
		}{{"GET", "/api/v1/roles/options", "", domain.ReadPermission, false}, {"GET", "/api/v1/roles/10", "", domain.ReadPermission, false}, {"HEAD", "/api/v1/roles", "", domain.ReadPermission, false}, {"POST", "/api/v1/roles", shared.RoleCreationBody, domain.CreatePermission, true}, {"PATCH", "/api/v1/roles/10", shared.RoleUpdateBody, domain.UpdatePermission, false}, {"PATCH", "/api/v1/roles/10/status", shared.RoleStatusBody, domain.UpdatePermission, true}, {"PUT", "/api/v1/roles/10/permissions", shared.RolePermissionReplacementBody, domain.PermissionUpdatePermission, true}} {
			t.Run(grant+"/"+op.method+op.path, func(t *testing.T) {
				me, commands := 0, 0
				user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
					me++
					u := shared.MeUserData()
					u.Permissions = map[string]bool{grant: true}
					return u, nil
				}}
				sdk := &clientmocks.RolePermissionReplacementService{Replace: func(_ context.Context, r *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
					commands++
					return shared.ReplacedRolePermissions(r), nil
				}}
				app := newReplacementApp(t, user, sdk)
				req := httptest.NewRequest(op.method, op.path, strings.NewReader(op.body))
				req.Header.Set("Authorization", "Bearer owner")
				req.Header.Set("Version", "9007199254740993")
				if op.key {
					req.Header.Set("Idempotency-Key", "key,  1")
				}
				if op.method == "GET" || op.method == "HEAD" || op.method == "POST" {
					req.Header["Version"] = []string{"bad", "bad"}
				}
				res, err := app.Test(req)
				raw := testutils.ResponseBody(t, res, err)
				want := 403
				if grant == op.grant {
					want = 200
				}
				expectedCommands := 0
				if want == 200 && op.method == "PUT" {
					expectedCommands = 1
				}
				if res.StatusCode != want || me != 1 || commands != expectedCommands {
					t.Fatal(res.StatusCode, want, me, commands, raw)
				}
			})
		}
	}
}

func replacementReplay(t *testing.T) {
	step, calls := 0, 0
	encoder := grpcerror.NewEncoder(mapping.RoleCodeMappings()...)
	user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
		calls++
		u := shared.MeUserData()
		u.Permissions = map[string]bool{domain.PermissionUpdatePermission: true}
		return u, nil
	}}
	sdk := &clientmocks.RolePermissionReplacementService{Replace: func(_ context.Context, r *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
		calls++
		switch step {
		case 0, 1:
			return shared.ReplacedRolePermissions(r), nil
		case 2, 3, 4:
			return nil, encoder.Encode(roleerrors.ErrIdempotencyConflict, locale.English)
		case 5:
			return shared.ReplacedRolePermissions(r), nil
		default:
			return nil, common.ErrForbidden
		}
	}}
	app := newReplacementApp(t, user, sdk)
	for step = 0; step < 7; step++ {
		body := shared.RolePermissionReplacementBody
		switch step {
		case 1:
			body = `{"permissions":{"codes":["clm.contract.read"," clm.contract.read "]},"reason":"调整审核权限"}`
		case 2:
			body = `{"permissions":{"codes":[]},"reason":"调整审核权限"}`
		case 3:
			body = `{"permissions":{"codes":["clm.contract.read"]},"reason":"different reason"}`
		}
		req := replacementRequest(body)
		if step == 4 {
			req.Header.Set("Version", "2")
		}
		if step == 5 {
			req.URL.Path = "/api/v1/roles/11/permissions"
		}
		res, err := app.Test(req)
		raw := testutils.ResponseBody(t, res, err)
		want := 200
		if step >= 2 && step <= 4 {
			want = 409
		}
		if step == 6 {
			want = 403
		}
		if res.StatusCode != want || calls != (step+1)*2 {
			t.Fatal(step, raw, calls)
		}
		if step <= 1 {
			var got, expected map[string]any
			_ = json.Unmarshal([]byte(raw), &got)
			_ = json.Unmarshal([]byte(shared.RolePermissionReplacementJSON), &expected)
			if !reflect.DeepEqual(got, expected) {
				t.Fatal(raw)
			}
		}
	}
}
