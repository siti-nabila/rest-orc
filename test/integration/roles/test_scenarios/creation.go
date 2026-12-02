package test_scenarios

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	applicationerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/application"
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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const creatorBearer = "Bearer role-creator"

func newCreationApp(t *testing.T, user authservice.Service, sdk authservice.RoleCreationService, before ...fiber.Handler) *fiber.App {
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
	c, err := authservice.NewWithRoleCreationService(tr, user, &clientmocks.ProfileService{}, &clientmocks.PasswordService{}, &clientmocks.SessionService{}, &clientmocks.SelfSessionService{}, &clientmocks.AdminSessionService{}, &clientmocks.UserDetailService{}, &clientmocks.UserStatusService{}, &clientmocks.UserProfileService{}, &clientmocks.UserCreationService{}, &clientmocks.RoleCatalogService{}, &clientmocks.UserRoleManagementService{}, &clientmocks.ApplicationCatalogService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.PermissionCatalogService{}, sdk)
	if err != nil {
		t.Fatal(err)
	}
	return shared.NewApp(t, c, before...)
}

func creationRequest(body string) *http.Request {
	r := httptest.NewRequest("POST", "/api/v1/roles?application_code=iam&code=iam.forged&idempotency_key=forged", strings.NewReader(body))
	r.Header.Set("Authorization", creatorBearer)
	r.Header.Set("Idempotency-Key", "create,key")
	r.Header["Version"] = []string{"bad", "bad"}
	r.Header.Set(locale.HTTPHeader, "id-ID")
	r.Header.Set("X-Service-Token", "browser-secret")
	return r
}

func CreationScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "role creation independent safe business fields in EN ID ZH", Run: creationLocalFields}, {Name: "role creation HTTP exact command fresh replay authority shape and malformed results", Run: creationOutcomes}, {Name: "role creation shared encoded business field retry and context failures", Run: creationErrors}}
}

func creationOutcomes(t *testing.T) {
	for _, mode := range []string{"success", "custom IAM", "custom IAM producer denial", "replay", "empty set", "large set", "omitted description", "unknown fields", "missing bearer", "cookie only", "Me failure", "invalid Me", "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "update only", "permission update only", "catalog only", "assignment only", "invalid business", "null required", "invalid body", "nil response", "nil role", "bad state", "bad version", "wrong identity", "wrong set", "preflight", "denied origin", "GET needs read", "detail needs read", "unversioned", "create alias", "PUT alias"} {
		t.Run(mode, func(t *testing.T) {
			calls := []string{}
			md := metadata.Pairs("authorization", "Bearer parent", "version", "old", "idempotency-key", "old", "x-request-id", "creation-http")
			parent := metadata.NewOutgoingContext(context.Background(), md)
			user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
				calls = append(calls, "Me")
				if mode == "Me failure" {
					return nil, common.ErrUnauthorized
				}
				u := shared.MeUserData()
				u.RoleCodes = nil
				u.RoleNames = nil
				u.Permissions = map[string]bool{domain.CreatePermission: true}
				switch mode {
				case "invalid Me":
					u.Id = 0
				case "restricted":
					u.MustChangePassword = true
				case "missing grant":
					u.Permissions = nil
				case "false grant":
					u.Permissions[domain.CreatePermission] = false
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
				case "update only":
					u.Permissions = map[string]bool{"iam.role.update": true}
				case "permission update only":
					u.Permissions = map[string]bool{"iam.role.permission.update": true}
				case "catalog only":
					u.Permissions = map[string]bool{"iam.permission.read": true}
				case "assignment only":
					u.Permissions = map[string]bool{"iam.user.role.grant": true}
				}
				return u, nil
			}}
			applicationCode, roleCode := "clm", "clm.reviewer"
			selected := []string{"clm.contract.read", "clm.contract.update"}
			customIAM := strings.HasPrefix(mode, "custom IAM")
			if customIAM {
				applicationCode, roleCode = "iam", "iam.custom_operator"
				selected = []string{"iam.user.create", "iam.user.read"}
			}
			if mode == "empty set" {
				selected = nil
			}
			if mode == "large set" {
				selected = nil
				for i := 0; i < 40; i++ {
					selected = append(selected, fmt.Sprintf("clm.doc_%d.read", i))
				}
				sort.Strings(selected)
			}
			sdk := &clientmocks.RoleCreationService{Create: func(c context.Context, r *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
				calls = append(calls, "CreateRole")
				actual, _ := metadata.FromOutgoingContext(c)
				if !reflect.DeepEqual(actual.Get("authorization"), []string{creatorBearer}) || actual.Get("x-request-id")[0] != "creation-http" || !reflect.DeepEqual(actual.Get("idempotency-key"), []string{"create,key"}) || len(actual.Get("version")) != 0 || len(actual.Get("x-service-token")) != 0 || len(actual.Get("namespace")) != 0 {
					t.Error(actual)
				}
				if _, ok := c.Deadline(); !ok {
					t.Error("no bounded context")
				}
				if r.ApplicationCode != applicationCode || r.Code != roleCode || r.Name != "审核员" || !slices.Equal(r.PermissionCodes, selected) || (r.Description == nil) != (mode == "omitted description") || r.Description != nil && *r.Description != "" {
					t.Error(r, selected)
				}
				out := shared.CreatedRole(r)
				switch mode {
				case "custom IAM producer denial":
					return nil, status.Error(codes.PermissionDenied, "private-sentinel")
				case "nil response":
					return nil, nil
				case "nil role":
					out.Role = nil
				case "bad state":
					out.Role.Status = "DISABLED"
				case "bad version":
					out.Role.Version = 2
				case "wrong identity":
					out.Role.Code = "clm.other"
				case "wrong set":
					out.Permissions = out.Permissions[:1]
				}
				return out, nil
			}}
			app := newCreationApp(t, user, sdk, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
			body := shared.RoleCreationBody
			if customIAM || mode == "empty set" || mode == "large set" {
				raw, _ := json.Marshal(map[string]any{"application_code": " " + applicationCode + " ", "code": " " + roleCode + " ", "name": " 审核员 ", "description": " ", "permission_codes": selected})
				body = string(raw)
			}
			if mode == "omitted description" {
				body = strings.Replace(body, `"description":" \t ",`, "", 1)
			}
			if mode == "unknown fields" {
				body = strings.TrimSuffix(body, "}") + `,"status":false,"is_system":[],"role_code":{},"version":[],"reason":true,"permissions":7,"idempotency_key":null}`
			}
			want, n := 200, 2
			switch mode {
			case "custom IAM producer denial":
				want = http.StatusForbidden
			case "invalid business":
				body = `{}`
				want, n = 400, 1
			case "null required":
				body = `{"application_code":null,"name":null,"code":null}`
				want, n = 400, 1
			case "invalid body":
				body = "["
				want, n = 400, 1
			case "Me failure", "invalid Me":
				want, n = 401, 1
			case "restricted", "missing grant", "false grant", "wildcard", "prefix", "admin only", "read only", "update only", "permission update only", "catalog only", "assignment only":
				body = `{}`
				want, n = 403, 1
			case "nil response", "nil role", "bad state", "bad version", "wrong identity", "wrong set":
				want = 500
			}
			attempts := 1
			if mode == "replay" {
				attempts = 2
			}
			var first string
			for attempt := 0; attempt < attempts; attempt++ {
				req := creationRequest(body)
				switch mode {
				case "missing bearer", "cookie only":
					req.Header.Del("Authorization")
					req.Header.Set("Cookie", "__Secure-refresh=cookie-secret")
					want, n = 401, 0
				case "preflight":
					req.Method = "OPTIONS"
					req.Header.Set("Origin", shared.BrowserOrigin)
					req.Header.Set("Access-Control-Request-Method", "POST")
					want, n = 204, 0
				case "denied origin":
					req.Header.Set("Origin", "https://evil.test")
					want, n = 403, 0
				case "GET needs read":
					req.Method = "GET"
					want, n = 403, 1
				case "detail needs read":
					req.Method = "GET"
					req.URL.Path += "/10"
					want, n = 403, 1
				case "unversioned":
					req.URL.Path = "/roles"
					want, n = 404, 0
				case "create alias":
					req.URL.Path += "/create"
					want, n = 500, 0
				case "PUT alias":
					req.Method = "PUT"
					want, n = 500, 0
				}
				res, err := app.Test(req)
				text := testutils.ResponseBody(t, res, err)
				if res.StatusCode != want || len(calls) != n*(attempt+1) || len(res.Cookies()) != 0 || mode != "unversioned" && res.Header.Get("Cache-Control") != "no-store" || strings.Contains(text, "browser-secret") || strings.Contains(text, creatorBearer) || strings.Contains(text, "private-sentinel") {
					t.Fatal(mode, res.StatusCode, want, calls, text)
				}
				if mode == "success" && text != shared.RoleCreationJSON {
					t.Fatal(text, shared.RoleCreationJSON)
				}
				if want == 200 {
					var env struct {
						Code, Message string
						Data          map[string]json.RawMessage
					}
					_ = json.Unmarshal([]byte(text), &env)
					var role map[string]json.RawMessage
					_ = json.Unmarshal(env.Data["role"], &role)
					var permissions []map[string]json.RawMessage
					_ = json.Unmarshal(env.Data["permissions"], &permissions)
					if env.Code != "SS" || env.Message != "Role created successfully." || len(env.Data) != 2 || len(role) != 13 || string(role["version"]) != `"1"` || string(role["is_system"]) != "false" || len(permissions) != len(selected) {
						t.Fatal(text)
					}
					for _, p := range permissions {
						if len(p) != 5 {
							t.Fatal(text)
						}
					}
					if len(selected) == 0 && string(env.Data["permissions"]) != "[]" {
						t.Fatal(text)
					}
					if attempt > 0 && first != text {
						t.Fatal("replay snapshot changed")
					}
					first = text
				} else if want != 204 && !strings.Contains(text, `"data":[]`) {
					t.Fatal(text)
				}
			}
			if n == 2 {
				for i := 0; i < len(calls); i += 2 {
					if !reflect.DeepEqual(calls[i:i+2], []string{"Me", "CreateRole"}) {
						t.Fatal(calls)
					}
				}
			}
			after, _ := metadata.FromOutgoingContext(parent)
			if !reflect.DeepEqual(after, md) {
				t.Fatal("parent mutation")
			}
		})
	}
}

func creationErrors(t *testing.T) {
	encoder := grpcerror.NewEncoder(append(mapping.RoleCodeMappings(), mapping.ApplicationCodeMappings()...)...)
	for _, stage := range []string{"Me", "CreateRole"} {
		for _, tc := range []struct {
			name string
			err  error
			want int
		}{
			{"duplicate", encoder.Encode(roleerrors.ErrRoleCodeAlreadyExists, locale.Indonesian), 409},
			{"conflict", encoder.Encode(roleerrors.ErrIdempotencyConflict, locale.Indonesian), 409},
			{"busy", encoder.Encode(roleerrors.ErrResourceBusy, locale.Indonesian), 409},
			{"invalid permission set", encoder.Encode(roleerrors.ErrInvalidPermissionSet, locale.Indonesian), 400},
			{"missing application", encoder.Encode(applicationerrors.ErrApplicationNotFound, locale.Indonesian), 404},
			{"inactive application", encoder.Encode(applicationerrors.ErrApplicationInactive, locale.Indonesian), 409},
			{"system application", encoder.Encode(applicationerrors.ErrSystemApplicationProtected, locale.Indonesian), 409},
			{"denied", status.Error(codes.PermissionDenied, "private-sentinel"), 403},
			{"fields", testutils.ServiceFieldError(t, 429), 429},
			{"dependency", testutils.ServiceFieldError(t, 503), 503},
			{"cancel", context.Canceled, 499}, {"deadline", context.DeadlineExceeded, 504}, {"unknown", status.Error(codes.Internal, "private-sentinel"), 500},
		} {
			t.Run(stage+"/"+tc.name, func(t *testing.T) {
				calls := 0
				user := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
					calls++
					if stage == "Me" {
						return nil, tc.err
					}
					u := shared.MeUserData()
					u.Permissions = map[string]bool{domain.CreatePermission: true}
					return u, nil
				}}
				sdk := &clientmocks.RoleCreationService{Create: func(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
					calls++
					return nil, tc.err
				}}
				app := newCreationApp(t, user, sdk)
				res, err := app.Test(creationRequest(shared.RoleCreationBody))
				body := testutils.ResponseBody(t, res, err)
				n := 2
				if stage == "Me" {
					n = 1
				}
				if res.StatusCode != tc.want || calls != n || len(res.Cookies()) != 0 || res.Header.Get("Cache-Control") != "no-store" || !strings.Contains(body, `"data":[]`) || strings.Contains(body, "private-sentinel") {
					t.Fatal(res.StatusCode, tc.want, calls, body)
				}
				if tc.name == "fields" || tc.name == "dependency" {
					testutils.AssertServiceErrorResponse(t, res, body, tc.want)
				}
			})
		}
	}
}
