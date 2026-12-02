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
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

func newUpdateApp(t *testing.T, user authservice.Service, sdk authservice.RoleUpdateService, before ...fiber.Handler) *fiber.App {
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
	c, err := authservice.NewWithRoleUpdateService(tr, user, &clientmocks.ProfileService{}, &clientmocks.PasswordService{}, &clientmocks.SessionService{}, &clientmocks.SelfSessionService{}, &clientmocks.AdminSessionService{}, &clientmocks.UserDetailService{}, &clientmocks.UserStatusService{}, &clientmocks.UserProfileService{}, &clientmocks.UserCreationService{}, &clientmocks.RoleCatalogService{}, &clientmocks.UserRoleManagementService{}, &clientmocks.ApplicationCatalogService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.PermissionCatalogService{}, &clientmocks.RoleCreationService{}, sdk)
	if err != nil {
		t.Fatal(err)
	}
	return shared.NewApp(t, c, before...)
}
func updateRequest(body string) *http.Request {
	r := httptest.NewRequest("PATCH", "/api/v1/roles/00010?role_id=99&name=forged&version=1&idempotency_key=forged", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer updater")
	r.Header.Set("Version", "9007199254740993")
	r.Header.Set("Idempotency-Key", "key,  1")
	r.Header.Set(locale.HTTPHeader, "id-ID")
	return r
}
func UpdateScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "update HTTP masks authority preconditions and safe result", Run: updateOutcomes}, {Name: "update local independent localized fields", Run: updateLocalFields}, {Name: "update authoritative keyed replay conflict and target scopes", Run: updateReplay}, {Name: "update safe dependency and business failures", Run: updateErrors}}
}

func updateOutcomes(t *testing.T) {
	for _, mode := range []string{"success", "name only", "description only", "null description", "no key", "no-op", "replay", "Unicode boundaries", "unknown fields", "empty selection", "all null", "unknown only", "missing bearer", "cookie only", "Me failure", "invalid Me", "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "create only", "permission update only", "nil response", "nil role", "wrong target", "bad version", "preflight", "denied origin", "allowed origin", "GET needs read", "POST needs create", "unversioned", "action alias", "PUT alias", "DELETE alias", "collection PATCH"} {
		t.Run(mode, func(t *testing.T) {
			calls := []string{}
			md := metadata.Pairs("authorization", "Bearer parent", "version", "old", "idempotency-key", "old", "x-request-id", "update-http")
			parent := metadata.NewOutgoingContext(context.Background(), md)
			user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
				calls = append(calls, "Me")
				if mode == "Me failure" {
					return nil, common.ErrUnauthorized
				}
				u := shared.MeUserData()
				u.RoleCodes = nil
				u.RoleNames = nil
				u.Permissions = map[string]bool{domain.UpdatePermission: true}
				switch mode {
				case "invalid Me":
					u.Id = 0
				case "restricted":
					u.MustChangePassword = true
				case "missing grant":
					u.Permissions = nil
				case "false grant":
					u.Permissions[domain.UpdatePermission] = false
				case "wildcard":
					u.Permissions = map[string]bool{"iam.role.*": true}
				case "prefix":
					u.Permissions = map[string]bool{"iam.role": true}
				case "admin only":
					u.Permissions = nil
					u.RoleCodes = []int32{2}
					u.RoleNames = []string{"admin"}
				case "read only":
					u.Permissions = map[string]bool{domain.ReadPermission: true}
				case "create only":
					u.Permissions = map[string]bool{domain.CreatePermission: true}
				case "permission update only":
					u.Permissions = map[string]bool{"iam.role.permission.update": true}
				}
				return u, nil
			}}
			body := shared.RoleUpdateBody
			name, desc := proto.String("审核员"), proto.String("")
			mask := []string{"name", "description"}
			switch mode {
			case "name only":
				body = `{"name":" 审核员 "}`
				desc = nil
				mask = []string{"name"}
			case "null description":
				body = `{"name":" 审核员 ","description":null}`
				desc = nil
				mask = []string{"name"}
			case "description only":
				body = `{"name":null,"description":" \t "}`
				name = nil
				mask = []string{"description"}
			case "Unicode boundaries":
				body = `{"name":"` + strings.Repeat("审", 50) + `","description":"` + strings.Repeat("审", 100) + `"}`
				name = proto.String(strings.Repeat("审", 50))
				desc = proto.String(strings.Repeat("审", 100))
			case "unknown fields":
				body = strings.TrimSuffix(body, "}") + `,"field_mask":[],"id":{},"role_id":999,"code":false,"application_code":{},"status":true,"permissions":[],"version":{},"expected_role_version":[],"reason":[],"idempotency_key":null}`
			}
			sdk := &clientmocks.RoleUpdateService{Update: func(c context.Context, r *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
				calls = append(calls, "UpdateRole")
				actual, _ := metadata.FromOutgoingContext(c)
				keys := []string{"key,  1"}
				if mode == "no key" {
					keys = nil
				}
				if !reflect.DeepEqual(actual.Get("idempotency-key"), keys) || len(actual.Get("version")) != 0 || actual.Get("authorization")[0] != "Bearer updater" || actual.Get("x-request-id")[0] != "update-http" || len(actual.Get("x-service-token")) != 0 {
					t.Error(actual)
				}
				if r.RoleId != 10 || r.ExpectedRoleVersion == nil || *r.ExpectedRoleVersion != 9007199254740993 || !reflect.DeepEqual(r.Name, name) || !reflect.DeepEqual(r.Description, desc) || !reflect.DeepEqual(r.FieldMask.Paths, mask) {
					t.Error(r)
				}
				out := shared.UpdatedRole(r)
				if mode == "no-op" || mode == "replay" {
					out.Changed = false
				}
				switch mode {
				case "nil response":
					return nil, nil
				case "nil role":
					out.Role = nil
				case "wrong target":
					out.Role.Id = 99
				case "bad version":
					out.Role.Version = 0
				}
				return out, nil
			}}
			app := newUpdateApp(t, user, sdk, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
			want, n := 200, 2
			switch mode {
			case "empty selection":
				body = `{}`
				want, n = 400, 1
			case "all null":
				body = `{"name":null,"description":null}`
				want, n = 400, 1
			case "unknown only":
				body = `{"field_mask":["status"],"status":"ACTIVE"}`
				want, n = 400, 1
			case "Me failure", "invalid Me":
				want, n = 401, 1
			case "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "create only", "permission update only", "GET needs read", "POST needs create":
				want, n = 403, 1
			case "nil response", "nil role", "wrong target", "bad version":
				want = 500
			case "missing bearer", "cookie only":
				want, n = 401, 0
			case "preflight":
				want, n = 204, 0
			case "denied origin":
				want, n = 403, 0
			case "unversioned", "action alias", "PUT alias", "DELETE alias", "collection PATCH":
				want, n = 404, 0
			}
			req := updateRequest(body)
			switch mode {
			case "no key":
				req.Header.Del("Idempotency-Key")
			case "missing bearer", "cookie only":
				req.Header.Del("Authorization")
				req.Header.Set("Cookie", "__Secure-refresh=forged")
			case "preflight":
				req.Method = "OPTIONS"
				req.Header.Set("Origin", shared.BrowserOrigin)
				req.Header.Set("Access-Control-Request-Method", "PATCH")
				req.Header.Set("Access-Control-Request-Headers", "Version,Idempotency-Key")
			case "denied origin":
				req.Header.Set("Origin", "https://evil.test")
			case "allowed origin":
				req.Header.Set("Origin", shared.BrowserOrigin)
			case "GET needs read":
				req.Method = "GET"
			case "POST needs create":
				req.Method = "POST"
				req.URL.Path = "/api/v1/roles"
			case "unversioned":
				req.URL.Path = "/roles/10"
			case "action alias":
				req.URL.Path = "/api/v1/roles/10/update"
			case "PUT alias":
				req.Method = "PUT"
			case "DELETE alias":
				req.Method = "DELETE"
			case "collection PATCH":
				req.URL.Path = "/api/v1/roles"
			}
			res, err := app.Test(req)
			raw := testutils.ResponseBody(t, res, err)
			// Preserve the existing shared mapper behavior for unsupported methods.
			if mode == "PUT alias" || mode == "DELETE alias" || mode == "collection PATCH" {
				want = 500
			}
			if res.StatusCode != want || len(calls) != n || len(res.Cookies()) != 0 {
				t.Fatal(mode, res.StatusCode, want, calls, raw)
			}
			if mode != "unversioned" && mode != "action alias" && res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.Header)
			}
			if n == 2 && !reflect.DeepEqual(calls, []string{"Me", "UpdateRole"}) {
				t.Fatal(calls)
			}
			if want == 200 {
				var env struct{ Data map[string]json.RawMessage }
				_ = json.Unmarshal([]byte(raw), &env)
				var role map[string]json.RawMessage
				_ = json.Unmarshal(env.Data["role"], &role)
				if len(env.Data) != 2 || len(role) != 13 || string(role["version"]) != `"9007199254740993"` || string(role["status"]) != `"DISABLED"` || string(env.Data["changed"]) != map[bool]string{true: "false", false: "true"}[mode == "no-op" || mode == "replay"] {
					t.Fatal(raw)
				}
			}
			if !reflect.DeepEqual(md.Get("idempotency-key"), []string{"old"}) || md.Get("authorization")[0] != "Bearer parent" {
				t.Fatal("parent changed")
			}
		})
	}
}

func updateLocalFields(t *testing.T) {
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		t.Run(string(lang), func(t *testing.T) {
			calls := 0
			user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
				calls++
				u := shared.MeUserData()
				u.Permissions = map[string]bool{domain.UpdatePermission: true}
				return u, nil
			}}
			app := newUpdateApp(t, user, &clientmocks.RoleUpdateService{})
			payload, _ := json.Marshal(map[string]string{"name": strings.Repeat("审", 51), "description": strings.Repeat("审", 101)})
			req := updateRequest(string(payload))
			req.Header.Set(locale.HTTPHeader, string(lang))
			res, err := app.Test(req)
			body := testutils.ResponseBody(t, res, err)
			var env struct{ Errors map[string][]string }
			_ = json.Unmarshal([]byte(body), &env)
			if res.StatusCode != 400 || calls != 1 || len(env.Errors) != 2 || len(env.Errors["name"]) != 1 || len(env.Errors["description"]) != 1 || len(res.Cookies()) != 0 {
				t.Fatal(body)
			}
		})
	}
}

func updateReplay(t *testing.T) {
	calls := []string{}
	step := 0
	encoder := grpcerror.NewEncoder(mapping.RoleCodeMappings()...)
	original := shared.UpdatedRole(&rolev1.UpdateRoleRequest{RoleId: 10, ExpectedRoleVersion: proto.Uint64(9007199254740993), Name: proto.String("审核员"), Description: proto.String("")})
	original.Changed = false
	user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
		calls = append(calls, "Me")
		u := shared.MeUserData()
		u.Permissions = map[string]bool{domain.UpdatePermission: true}
		return u, nil
	}}
	sdk := &clientmocks.RoleUpdateService{Update: func(_ context.Context, r *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
		calls = append(calls, "UpdateRole")
		switch step {
		case 0, 1:
			return proto.Clone(original).(*rolev1.UpdateRoleResponse), nil
		case 2, 3, 4:
			return nil, encoder.Encode(roleerrors.ErrIdempotencyConflict, locale.English)
		case 5:
			return shared.UpdatedRole(r), nil
		default:
			return nil, common.ErrForbidden
		}
	}}
	app := newUpdateApp(t, user, sdk)
	for step = 0; step < 7; step++ {
		body := shared.RoleUpdateBody
		switch step {
		case 2:
			body = `{"name":"different","description":""}`
		case 3:
			body = `{"name":"审核员"}`
		}
		req := updateRequest(body)
		if step == 4 {
			req.Header.Set("Version", "2")
		}
		if step == 5 {
			req.URL.Path = "/api/v1/roles/11"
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
		if res.StatusCode != want || len(calls) != (step+1)*2 || calls[len(calls)-2] != "Me" || calls[len(calls)-1] != "UpdateRole" {
			t.Fatal(step, raw, calls)
		}
		if step <= 1 && !strings.Contains(raw, `"changed":false`) {
			t.Fatal(raw)
		}
		if step <= 1 {
			var got, expected map[string]any
			if json.Unmarshal([]byte(raw), &got) != nil || json.Unmarshal([]byte(shared.RoleUpdateJSON), &expected) != nil || !reflect.DeepEqual(got, expected) {
				t.Fatal("original no-op/replay shape", raw)
			}
		}
	}
}
