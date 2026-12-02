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

func newStatusApp(t *testing.T, user authservice.Service, sdk authservice.RoleStatusService, before ...fiber.Handler) *fiber.App {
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
	updater := &clientmocks.RoleUpdateService{Update: func(_ context.Context, r *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
		if r.Name == nil || *r.Name != "审核员" || r.Description != nil {
			t.Error("unexpected information input", r)
		}
		return shared.UpdatedRole(r), nil
	}}
	c, err := authservice.NewWithRoleStatusService(tr, user, &clientmocks.ProfileService{}, &clientmocks.PasswordService{}, &clientmocks.SessionService{}, &clientmocks.SelfSessionService{}, &clientmocks.AdminSessionService{}, &clientmocks.UserDetailService{}, &clientmocks.UserStatusService{}, &clientmocks.UserProfileService{}, &clientmocks.UserCreationService{}, &clientmocks.RoleCatalogService{}, &clientmocks.UserRoleManagementService{}, &clientmocks.ApplicationCatalogService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.PermissionCatalogService{}, &clientmocks.RoleCreationService{}, updater, sdk)
	if err != nil {
		t.Fatal(err)
	}
	return shared.NewApp(t, c, before...)
}
func statusRequest(body string) *http.Request {
	r := httptest.NewRequest("PATCH", "/api/v1/roles/00010/status?role_id=99&status=ACTIVE&reason=forged&version=1&idempotency_key=forged", strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer status-owner")
	r.Header.Set("Version", "9007199254740993")
	r.Header.Set("Idempotency-Key", "key,  1")
	r.Header.Set(locale.HTTPHeader, "id-ID")
	return r
}
func StatusScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "status HTTP exact payload authority compact results and existing route coexistence", Run: statusOutcomes}, {Name: "status independent localized semantic errors", Run: statusLocalFields}, {Name: "status original replay changed status reason version conflicts and target scopes", Run: statusReplay}, {Name: "status encoded business and dependency failures", Run: statusErrors}}
}

func statusOutcomes(t *testing.T) {
	for _, mode := range []string{"success", "active", "no-op", "replay", "disabled business application", "Unicode reason", "unknown fields", "missing fields", "null fields", "padded status", "missing key", "missing version", "missing bearer", "cookie only", "Me failure", "invalid Me", "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "create only", "permission update only", "nil response", "wrong target", "wrong status", "bad version", "preflight", "denied origin", "allowed origin", "GET needs read", "POST needs create", "information without key", "information status ignored", "GET status", "unversioned", "action alias", "enable alias", "disable alias", "self alias", "PUT alias", "DELETE alias", "collection status"} {
		t.Run(mode, func(t *testing.T) {
			calls := []string{}
			md := metadata.Pairs("authorization", "Bearer parent", "version", "old", "idempotency-key", "old", "x-request-id", "status-http")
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
			body := shared.RoleStatusBody
			state, reason := "DISABLED", "暂停审核员"
			switch mode {
			case "active":
				state = "ACTIVE"
				body = `{"status":"ACTIVE","reason":" 暂停审核员 "}`
			case "Unicode reason":
				reason = strings.Repeat("审", 500)
				body = `{"status":"DISABLED","reason":" ` + reason + ` "}`
			case "unknown fields":
				body = strings.TrimSuffix(body, "}") + `,"role_id":999,"name":[],"description":{},"status_code":false,"is_system":true,"permissions":[],"field_mask":{},"version":[],"expected_role_version":0,"idempotency_key":null}`
			}
			sdk := &clientmocks.RoleStatusService{Change: func(c context.Context, r *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
				calls = append(calls, "ChangeRoleStatus")
				actual, _ := metadata.FromOutgoingContext(c)
				if !reflect.DeepEqual(actual.Get("idempotency-key"), []string{"key,  1"}) || len(actual.Get("version")) != 0 || actual.Get("authorization")[0] != "Bearer status-owner" || actual.Get("x-request-id")[0] != "status-http" || len(actual.Get("x-service-token")) != 0 {
					t.Error(actual)
				}
				if r.RoleId != 10 || r.Status == nil || *r.Status != state || r.Reason != reason || r.ExpectedRoleVersion == nil || *r.ExpectedRoleVersion != 9007199254740993 {
					t.Error(r)
				}
				out := shared.RoleStatusResult(r)
				if mode == "success" || mode == "active" {
					out.Changed = true
				}
				switch mode {
				case "nil response":
					return nil, nil
				case "wrong target":
					out.RoleId++
				case "wrong status":
					out.Status = "ACTIVE"
				case "bad version":
					out.Version = 0
				}
				return out, nil
			}}
			app := newStatusApp(t, user, sdk, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
			want, n := 200, 2
			switch mode {
			case "missing fields":
				body = `{}`
				want, n = 400, 1
			case "null fields":
				body = `{"status":null,"reason":null}`
				want, n = 400, 1
			case "padded status":
				body = `{"status":" DISABLED ","reason":"reason"}`
				want, n = 400, 1
			case "missing key", "missing version", "collection status", "information status ignored":
				want, n = 400, 1
			case "Me failure", "invalid Me":
				want, n = 401, 1
			case "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "create only", "permission update only", "GET needs read", "POST needs create":
				want, n = 403, 1
			case "nil response", "wrong target", "wrong status", "bad version":
				want = 500
			case "missing bearer", "cookie only":
				want, n = 401, 0
			case "preflight":
				want, n = 204, 0
			case "denied origin":
				want, n = 403, 0
			case "GET status", "PUT alias", "DELETE alias":
				want, n = 500, 0
			case "unversioned", "action alias", "enable alias", "disable alias":
				want, n = 404, 0
			case "self alias":
				want, n = 400, 1
			case "information without key":
				body = `{"name":"审核员","status":"ACTIVE"}`
				n = 1
			}
			req := statusRequest(body)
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
				req.Header.Set("Access-Control-Request-Method", "PATCH")
				req.Header.Set("Access-Control-Request-Headers", "Version,Idempotency-Key")
			case "denied origin":
				req.Header.Set("Origin", "https://evil.test")
			case "allowed origin":
				req.Header.Set("Origin", shared.BrowserOrigin)
			case "GET needs read":
				req.Method = "GET"
				req.URL.Path = "/api/v1/roles/10"
			case "POST needs create":
				req.Method = "POST"
				req.URL.Path = "/api/v1/roles"
			case "information without key":
				req.Header.Del("Idempotency-Key")
				req.URL.Path = "/api/v1/roles/10"
			case "information status ignored":
				req.URL.Path = "/api/v1/roles/10"
			case "GET status":
				req.Method = "GET"
			case "unversioned":
				req.URL.Path = "/roles/10/status"
			case "action alias":
				req.URL.Path = "/api/v1/roles/10/status/change"
			case "enable alias":
				req.URL.Path = "/api/v1/roles/10/enable"
			case "disable alias":
				req.URL.Path = "/api/v1/roles/10/disable"
			case "self alias":
				req.URL.Path = "/api/v1/roles/me/status"
			case "PUT alias":
				req.Method = "PUT"
			case "DELETE alias":
				req.Method = "DELETE"
			case "collection status":
				req.URL.Path = "/api/v1/roles/status"
			}
			res, err := app.Test(req)
			raw := testutils.ResponseBody(t, res, err)
			if res.StatusCode != want || len(calls) != n || len(res.Cookies()) != 0 {
				t.Fatal(mode, res.StatusCode, want, calls, raw)
			}
			if mode != "unversioned" && mode != "action alias" && mode != "enable alias" && mode != "disable alias" && res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.Header)
			}
			if n == 2 && !reflect.DeepEqual(calls, []string{"Me", "ChangeRoleStatus"}) {
				t.Fatal(calls)
			}
			if want == 200 && mode != "information without key" {
				changed := "false"
				if mode == "success" || mode == "active" {
					changed = "true"
				}
				var env struct{ Data map[string]json.RawMessage }
				_ = json.Unmarshal([]byte(raw), &env)
				if len(env.Data) != 4 || string(env.Data["role_id"]) != "10" || string(env.Data["status"]) != `"`+state+`"` || string(env.Data["version"]) != `"9007199254740993"` || string(env.Data["changed"]) != changed || strings.Contains(raw, reason) {
					t.Fatal(raw)
				}
			}
			if !reflect.DeepEqual(md.Get("idempotency-key"), []string{"old"}) || md.Get("authorization")[0] != "Bearer parent" {
				t.Fatal("parent changed")
			}
		})
	}
}

func statusLocalFields(t *testing.T) {
	for _, lang := range []locale.Language{locale.English, locale.Indonesian, locale.Chinese} {
		t.Run(string(lang), func(t *testing.T) {
			calls := 0
			user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
				calls++
				u := shared.MeUserData()
				u.Permissions = map[string]bool{domain.UpdatePermission: true}
				return u, nil
			}}
			app := newStatusApp(t, user, &clientmocks.RoleStatusService{})
			raw, _ := json.Marshal(map[string]string{"status": "PRIVATE-SENTINEL", "reason": strings.Repeat("审", 501)})
			req := statusRequest(string(raw))
			req.Header.Set(locale.HTTPHeader, string(lang))
			res, err := app.Test(req)
			body := testutils.ResponseBody(t, res, err)
			var env struct{ Errors map[string][]string }
			_ = json.Unmarshal([]byte(body), &env)
			if res.StatusCode != 400 || calls != 1 || len(env.Errors) != 2 || len(env.Errors["status"]) != 1 || len(env.Errors["reason"]) != 1 || strings.Contains(strings.ToLower(body), "private-sentinel") {
				t.Fatal(body)
			}
		})
	}
}

func statusReplay(t *testing.T) {
	step := 0
	calls := []string{}
	encoder := grpcerror.NewEncoder(mapping.RoleCodeMappings()...)
	user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
		calls = append(calls, "Me")
		u := shared.MeUserData()
		u.Permissions = map[string]bool{domain.UpdatePermission: true}
		return u, nil
	}}
	sdk := &clientmocks.RoleStatusService{Change: func(_ context.Context, r *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
		calls = append(calls, "ChangeRoleStatus")
		switch step {
		case 0, 1:
			return &rolev1.ChangeRoleStatusResponse{RoleId: 10, Status: "DISABLED", Version: 9007199254740993}, nil
		case 2, 3, 4:
			return nil, encoder.Encode(roleerrors.ErrIdempotencyConflict, locale.English)
		case 5:
			return shared.RoleStatusResult(r), nil
		default:
			return nil, common.ErrForbidden
		}
	}}
	app := newStatusApp(t, user, sdk)
	for step = 0; step < 7; step++ {
		body := shared.RoleStatusBody
		switch step {
		case 2:
			body = `{"status":"ACTIVE","reason":"暂停审核员"}`
		case 3:
			body = `{"status":"DISABLED","reason":"different reason"}`
		}
		req := statusRequest(body)
		if step == 4 {
			req.Header.Set("Version", "2")
		}
		if step == 5 {
			req.URL.Path = "/api/v1/roles/11/status"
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
		if res.StatusCode != want || len(calls) != (step+1)*2 || calls[len(calls)-2] != "Me" || calls[len(calls)-1] != "ChangeRoleStatus" {
			t.Fatal(step, raw, calls)
		}
		if step <= 1 {
			var got, expected map[string]any
			_ = json.Unmarshal([]byte(raw), &got)
			_ = json.Unmarshal([]byte(shared.RoleStatusJSON), &expected)
			if !reflect.DeepEqual(got, expected) {
				t.Fatal(raw)
			}
		}
	}
}
