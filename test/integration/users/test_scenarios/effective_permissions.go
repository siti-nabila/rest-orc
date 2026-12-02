package test_scenarios

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func EffectivePermissionsScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "effective HTTP authority scope exact output and safe malformed failures", Run: effectiveHTTPOutcomes}, {Name: "effective HTTP fresh views and independent Me", Run: effectiveHTTPFresh}}
}

func newEffectiveApp(t *testing.T, user authservice.Service, sdk authservice.EffectivePermissionsService, before ...fiber.Handler) *fiber.App {
	t.Helper()
	c, err := authservice.NewWithEffectivePermissionsService(newTransport(t), user, &clientmocks.ProfileService{}, &clientmocks.PasswordService{}, &clientmocks.SessionService{}, &clientmocks.SelfSessionService{}, &clientmocks.AdminSessionService{}, &clientmocks.UserDetailService{}, &clientmocks.UserStatusService{}, &clientmocks.UserProfileService{}, &clientmocks.UserCreationService{}, &clientmocks.RoleCatalogService{}, &clientmocks.UserRoleManagementService{}, &clientmocks.ApplicationCatalogService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.PermissionCatalogService{}, &clientmocks.RoleCreationService{}, &clientmocks.RoleUpdateService{}, &clientmocks.RoleStatusService{}, &clientmocks.RolePermissionReplacementService{}, sdk)
	if err != nil {
		t.Fatal(err)
	}
	return shared.NewApp(t, c, before...)
}

func effectiveHTTPOutcomes(t *testing.T) {
	modes := []string{"success", "empty", "unknown application", "disabled application", "blank", "whitespace", "PENDING", "SUSPENDED", "DEACTIVATED", "max version", "missing bearer", "cookie only", "Me failure", "restricted", "missing grant", "false grant", "wildcard grant", "unrelated grant", "self target", "invalid target", "invalid filter", "double encoded filter", "invalid utf8 filter", "duplicate decoded key", "duplicate", "preflight", "denied origin", "no origin", "HEAD", "namespace denied", "current authority denied", "not found", "dependency", "nil result"}
	for name := range shared.InvalidEffectivePermissionsCases() {
		modes = append(modes, "malformed/"+name)
	}
	for _, self := range []bool{true, false} {
		for _, mode := range modes {
			t.Run(map[bool]string{true: "self", false: "target"}[self]+"/"+mode, func(t *testing.T) {
				sequence := []string{}
				target := uint64(23)
				if self || mode == "self target" {
					target = 17
				}
				filter := "sales"
				if mode == "blank" || mode == "whitespace" {
					filter = ""
				}
				if mode == "unknown application" {
					filter = "unknown"
				}
				if mode == "disabled application" {
					filter = "disabled"
				}
				user := &mocks.Service{MeFunc: func(c context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*userv1.UserData, error) {
					sequence = append(sequence, "Me")
					assertAuthorizationMetadata(t, c)
					if mode == "Me failure" {
						return nil, common.ErrUnauthorized
					}
					u := shared.MeUserData()
					u.Permissions = map[string]bool{"iam.user.read": true}
					u.RoleCodes = nil
					u.RoleNames = nil
					switch mode {
					case "restricted":
						u.MustChangePassword = true
					case "missing grant":
						u.Permissions = nil
					case "false grant":
						u.Permissions["iam.user.read"] = false
					case "wildcard grant":
						u.Permissions = map[string]bool{"iam.user.*": true}
					case "unrelated grant":
						u.Permissions = map[string]bool{"iam.role.read": true, "iam.permission.read": true}
					}
					return u, nil
				}}
				invoke := func(c context.Context, id uint64, app string) (*userv1.GetEffectivePermissionsResponse, error) {
					sequence = append(sequence, "effective")
					if id != target || app != filter {
						t.Fatal(id, app, target, filter)
					}
					md, _ := metadata.FromOutgoingContext(c)
					if len(md.Get("version")) != 0 || len(md.Get("idempotency-key")) != 0 {
						t.Fatal("read preconditions")
					}
					assertAuthorizationMetadata(t, c)
					switch mode {
					case "namespace denied", "current authority denied":
						return nil, status.Error(codes.PermissionDenied, "private-sentinel")
					case "not found":
						return nil, status.Error(codes.NotFound, "private-sentinel")
					case "dependency":
						return nil, status.Error(codes.Unavailable, "private-sentinel")
					case "nil result":
						return nil, nil
					}
					r := shared.EffectivePermissionsResponse(target)
					if mode == "empty" || mode == "unknown application" || mode == "disabled application" {
						r.Permissions = nil
					}
					if mode == "max version" {
						r.Version = 9223372036854775807
					}
					if mode == "PENDING" || mode == "SUSPENDED" || mode == "DEACTIVATED" {
						r.UserStatus = mode
					}
					if change := shared.InvalidEffectivePermissionsCases()[strings.TrimPrefix(mode, "malformed/")]; strings.HasPrefix(mode, "malformed/") && change != nil {
						change(r)
					}
					return r, nil
				}
				sdk := &clientmocks.EffectivePermissionsService{Self: func(c context.Context, r *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
					if !self {
						t.Fatal("wrong RPC")
					}
					return invoke(c, 17, r.ApplicationCode)
				}, Target: func(c context.Context, r *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
					if self {
						t.Fatal("wrong RPC")
					}
					return invoke(c, r.UserId, r.ApplicationCode)
				}}
				parent := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("version", "inherited", "idempotency-key", "inherited"))
				app := newEffectiveApp(t, user, sdk, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
				path := "/api/v1/users/000" + strconv.FormatUint(target, 10) + "/effective-permissions"
				if self {
					path = "/api/v1/me/effective-permissions"
				}
				if !self && mode == "invalid target" {
					path = "/api/v1/users/me/effective-permissions"
				}
				rawFilter := "\u2003" + filter + "\u00a0"
				if mode == "whitespace" {
					rawFilter = "\u2003\u00a0"
				}
				if mode == "invalid filter" {
					rawFilter = "Sales"
				}
				if mode != "blank" {
					path += "?application_code=" + url.QueryEscape(rawFilter) + "&page=bad&fields=password&user_id=99"
				}
				if mode == "double encoded filter" {
					path = strings.Replace(path, url.QueryEscape(rawFilter), "%2573ales", 1)
				}
				if mode == "invalid utf8 filter" {
					path = strings.Replace(path, url.QueryEscape(rawFilter), "%FF", 1)
				}
				if mode == "duplicate decoded key" {
					path += "&%61pplication_code=sales"
				}
				if mode == "duplicate" {
					path += "&application_code=sales"
				}
				req := httptest.NewRequest("GET", path, strings.NewReader("{"))
				req.Header.Set("Authorization", authorizationValue)
				req.Header.Set("Origin", shared.BrowserOrigin)
				req.Header.Set(locale.HTTPHeader, "id-ID")
				req.Header["Version"] = []string{"bad", "duplicate"}
				req.Header["Idempotency-Key"] = []string{"é", "duplicate"}
				want, n := 200, 2
				switch mode {
				case "missing bearer", "cookie only":
					req.Header.Del("Authorization")
					req.Header.Set("Cookie", "__Secure-refresh=forged")
					want, n = 401, 0
				case "Me failure":
					want, n = 401, 1
				case "restricted":
					want, n = 403, 1
				case "missing grant", "false grant", "wildcard grant", "unrelated grant":
					if !self {
						want, n = 403, 1
					}
				case "invalid target":
					if !self {
						want, n = 400, 1
					}
				case "invalid filter", "double encoded filter", "invalid utf8 filter", "duplicate decoded key", "duplicate":
					want, n = 400, 1
				case "preflight":
					req.Method = "OPTIONS"
					req.Header.Set("Access-Control-Request-Method", "GET")
					want, n = 204, 0
				case "denied origin":
					req.Header.Set("Origin", "https://evil.test")
					want, n = 403, 0
				case "no origin":
					req.Header.Del("Origin")
				case "HEAD":
					req.Method = "HEAD"
				case "namespace denied", "current authority denied":
					want = 403
				case "not found":
					want = 404
				case "dependency":
					want = 503
				case "nil result":
					want = 500
				case "PENDING", "SUSPENDED", "DEACTIVATED":
					if self {
						want = 500
					}
				}
				if strings.HasPrefix(mode, "malformed/") {
					want = 500
				}
				res, err := app.Test(req)
				body := testutils.ResponseBody(t, res, err)
				if res.StatusCode != want || len(sequence) != n || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 || strings.Contains(body, "private-sentinel") {
					t.Fatal(mode, res.StatusCode, want, body, sequence)
				}
				if n == 2 && !reflect.DeepEqual(sequence, []string{"Me", "effective"}) {
					t.Fatal(sequence)
				}
				md, _ := metadata.FromOutgoingContext(parent)
				if !reflect.DeepEqual(md.Get("version"), []string{"inherited"}) {
					t.Fatal("parent mutated")
				}
				if want == 200 && mode != "HEAD" {
					var out struct {
						Data struct {
							UserID      uint64            `json:"user_id"`
							Status      string            `json:"user_status"`
							Version     string            `json:"version"`
							Permissions []json.RawMessage `json:"permissions"`
						}
					}
					if json.Unmarshal([]byte(body), &out) != nil || out.Data.UserID != target || out.Data.Permissions == nil {
						t.Fatal(body)
					}
					if mode == "success" && !self && body != shared.EffectivePermissionsBody {
						t.Fatal(body)
					}
				}
			})
		}
	}
}

func effectiveHTTPFresh(t *testing.T) {
	calls := 0
	me := 0
	u := &mocks.Service{MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
		me++
		r := shared.MeUserData()
		r.Permissions = map[string]bool{"iam.user.read": true, "iam.forged": true}
		return r, nil
	}}
	sdk := &clientmocks.EffectivePermissionsService{Target: func(context.Context, *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
		calls++
		r := shared.EffectivePermissionsResponse(23)
		if calls == 2 {
			r.Permissions[0].Roles = r.Permissions[0].Roles[1:]
			r.Permissions = r.Permissions[:1]
		}
		return r, nil
	}}
	a := newEffectiveApp(t, u, sdk)
	bodies := []string{}
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/api/v1/users/23/effective-permissions", nil)
		req.Header.Set("Authorization", authorizationValue)
		res, err := a.Test(req)
		bodies = append(bodies, testutils.ResponseBody(t, res, err))
		if res.StatusCode != 200 || res.Header.Get("ETag") != "" {
			t.Fatal(res.StatusCode)
		}
	}
	if me != 2 || calls != 2 || bodies[0] == bodies[1] || !strings.Contains(bodies[1], `"version":"9007199254740993"`) || strings.Contains(bodies[1], "iam.forged") {
		t.Fatal(bodies, me, calls)
	}
}
