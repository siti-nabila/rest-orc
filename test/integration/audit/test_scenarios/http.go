package test_scenarios

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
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

const bearer = "Bearer audit-reader"

func newApp(t *testing.T, user authservice.Service, sdk authservice.AuditLogService, before ...fiber.Handler) *fiber.App {
	t.Helper()
	tr, e := grpcclient.New(grpcfixtures.ValidConfig())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := tr.Close(); e != nil {
			t.Error(e)
		}
	})
	c, e := authservice.NewWithAuditLogService(tr, user, &clientmocks.ProfileService{}, &clientmocks.PasswordService{}, &clientmocks.SessionService{}, &clientmocks.SelfSessionService{}, &clientmocks.AdminSessionService{}, &clientmocks.UserDetailService{}, &clientmocks.UserStatusService{}, &clientmocks.UserProfileService{}, &clientmocks.UserCreationService{}, &clientmocks.RoleCatalogService{}, &clientmocks.UserRoleManagementService{}, &clientmocks.ApplicationCatalogService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.PermissionCatalogService{}, &clientmocks.RoleCreationService{}, &clientmocks.RoleUpdateService{}, &clientmocks.RoleStatusService{}, &clientmocks.RolePermissionReplacementService{}, &clientmocks.EffectivePermissionsService{}, sdk)
	if e != nil {
		t.Fatal(e)
	}
	return shared.NewApp(t, c, before...)
}
func request() *http.Request {
	r := httptest.NewRequest("GET", "/api/v1/audit-logs", strings.NewReader(`{"permissions":{"iam.audit.read":true},"actor_user_id":99`))
	r.Header.Set("Authorization", bearer)
	r.Header.Set(locale.HTTPHeader, "id-ID")
	r.Header.Set("X-Service-Token", "browser-secret")
	r.Header["Version"] = []string{"bad", "bad"}
	r.Header["Idempotency-Key"] = []string{"bad", "bad"}
	r.Header.Set("Cookie", "__Secure-refresh=browser-refresh")
	return r
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "existing HTTP transport budget rejects oversized requests before RPC", Run: transportBudget}, {Name: "controlled localized registered structured retry and fallback matrix", Run: localizedErrors}, {Name: "authority grant independence browser and absent aliases", Run: authority}, {Name: "single decode exact selector page cursor and time combinations", Run: queries}, {Name: "historical sparse fresh pages and complete malformed failures", Run: pages}, {Name: "controlled HTTP safe encoded field retry fallback and context errors", Run: failures}}
}
func verifiedMe(t *testing.T, calls *[]string) *mocks.Service {
	return &mocks.Service{MeFunc: func(c context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*userv1.UserData, error) {
		*calls = append(*calls, "Me")
		md, _ := metadata.FromOutgoingContext(c)
		if !reflect.DeepEqual(md.Get("authorization"), []string{bearer}) {
			t.Error(md)
		}
		u := shared.MeUserData()
		u.RoleCodes = nil
		u.RoleNames = nil
		u.Permissions = map[string]bool{domain.ReadPermission: true}
		return u, nil
	}}
}
func authority(t *testing.T) {
	for _, mode := range []string{"success", "HEAD", "missing bearer", "cookie only", "restricted", "role only", "wildcard", "false grant", "user read", "catalog read", "session read", "assignment grant", "forged actor", "no grant invalid query", "invalid query", "preflight", "denied origin", "allowed origin", "unversioned", "detail", "options", "search", "export", "self", "post", "put", "patch", "delete"} {
		t.Run(mode, func(t *testing.T) {
			calls := []string{}
			user := verifiedMe(t, &calls)
			me := user.MeFunc
			user.MeFunc = func(c context.Context, r *emptypb.Empty, o ...grpc.CallOption) (*userv1.UserData, error) {
				u, e := me(c, r, o...)
				switch mode {
				case "restricted":
					u.MustChangePassword = true
				case "role only", "no grant invalid query":
					u.RoleCodes = []int32{1}
					u.RoleNames = []string{"admin"}
					u.Permissions = nil
				case "wildcard":
					u.Permissions = map[string]bool{"*": true, "iam.audit.*": true}
				case "false grant":
					u.Permissions[domain.ReadPermission] = false
				case "user read":
					u.Permissions = map[string]bool{"iam.user.read": true}
				case "catalog read":
					u.Permissions = map[string]bool{"iam.permission.read": true, "iam.role.read": true, "iam.application.read": true}
				case "session read":
					u.Permissions = map[string]bool{"iam.user.session.read": true}
				case "assignment grant":
					u.Permissions = map[string]bool{"iam.user.role.grant": true}
				}
				return u, e
			}
			sdk := &clientmocks.AuditLogService{List: func(c context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
				calls = append(calls, "ListAuditLogs")
				if mode == "forged actor" && (r.Filter.GetActorUserId() != 99 || r.Filter.ActorService != "DeletedService") {
					t.Error(r)
				}
				return shared.AuditLogResponse(), nil
			}}
			app := newApp(t, user, sdk)
			req := request()
			want, n := 200, 2
			switch mode {
			case "HEAD":
				req.Method = "HEAD"
			case "missing bearer", "cookie only":
				req.Header.Del("Authorization")
				want, n = 401, 0
			case "restricted", "role only", "wildcard", "false grant", "user read", "catalog read", "session read", "assignment grant":
				want, n = 403, 1
			case "no grant invalid query":
				req.URL.RawQuery = "page=bad&fields=password"
				want, n = 403, 1
			case "invalid query":
				req.URL.RawQuery = "page=bad&fields=password"
				want, n = 400, 1
			case "forged actor":
				req.URL.RawQuery = "actor_user_id=99&actor_service=DeletedService"
			case "preflight":
				req.Method = "OPTIONS"
				req.Header.Set("Origin", shared.BrowserOrigin)
				req.Header.Set("Access-Control-Request-Method", "GET")
				want, n = 204, 0
			case "denied origin":
				req.Header.Set("Origin", "https://evil.test")
				want, n = 403, 0
			case "allowed origin":
				req.Header.Set("Origin", shared.BrowserOrigin)
			case "unversioned":
				req.URL.Path = "/audit-logs"
				want, n = 404, 0
			case "detail", "options", "search", "export":
				req.URL.Path += "/" + mode
				want, n = 404, 0
			case "self":
				req.URL.Path = "/api/v1/me/audit-logs"
				want, n = 404, 1
			case "post", "put", "patch", "delete":
				req.Method = strings.ToUpper(mode)
				// Unsupported methods retain the shared mapper's existing fallback.
				want, n = 500, 0
			}
			res, e := app.Test(req)
			body := testutils.ResponseBody(t, res, e)
			if res.StatusCode != want || len(calls) != n || len(res.Cookies()) != 0 {
				t.Fatal(mode, res.StatusCode, want, calls, body)
			}
			if !strings.Contains(mode, "unversioned") && req.URL.Path == "/api/v1/audit-logs" && res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.Header)
			}
			if n == 2 && !reflect.DeepEqual(calls, []string{"Me", "ListAuditLogs"}) {
				t.Fatal(calls)
			}
			if want == 200 && mode != "HEAD" && body != shared.AuditLogBody {
				t.Fatal(body)
			}
		})
	}
}
func queries(t *testing.T) {
	cases := map[string]bool{"": true, "page=0&limit=000": true, "page=2147483647&limit=100": true, "page=&limit=": false, "page=-1&limit=101": false, "page=2147483648": false, "actor_user_id=00017": true, "actor_user_id=": false, "actor_user_id=0": false, "actor_user_id=2147483648": false, "actor_service=%E2%80%83Service%C2%A0&action=UNKNOWN_*&target_type=User&target_id=deleted-nonnumeric": true, "target_type=USER": true, "target_id=23": false, "action=%20%20": true, "action=a%09b": false, "action=%FF": false, "last_id=%20%2525%2B%2F%3D%20": true, "occurred_from=2026-11-10T15:00:00.123456789%2B07:00": true, "occurred_before=2026-11-10T08:00:00.123456790Z": true, "occurred_from=0001-01-01T00:00:00Z&occurred_before=9999-12-31T23:59:59.999999999Z": true, "occurred_from=2026-11-10T08:00:00.0000000001Z": false, "occurred_from=2026-11-10": false, "occurred_before=": false, "namespace=forged&user_id=99&unknown=ignored": true}
	for _, key := range []string{"page", "limit", "last_id", "actor_user_id", "actor_service", "action", "target_type", "target_id", "occurred_from", "occurred_before"} {
		cases[key+"=1&"+key+"=1"] = false
	}
	for _, key := range []string{"fields", "sort", "search", "search_fields", "search_mode", "keyword"} {
		cases[key+"="] = false
	}
	cases["actor_user_id=17&actor%5fuser_id=17"] = false
	// The semantic 4096-byte bound is tested below HTTP in domain/gateway suites.
	// Encoded URL and headers still share the existing 4 KiB transport budget.
	cases["last_id="+strings.Repeat("%25", 512)] = true
	for raw, valid := range cases {
		t.Run(fmt.Sprintf("query_%d_%s", len(raw), raw[:min(70, len(raw))]), func(t *testing.T) {
			calls := []string{}
			sdk := &clientmocks.AuditLogService{List: func(c context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
				calls = append(calls, "ListAuditLogs")
				req := request()
				req.URL.RawQuery = raw
				input := domain.Input{}
				for k, v := range req.URL.Query() {
					input[k] = v
				}
				q, e := domain.ParseQuery(input)
				if e != nil {
					t.Error(e)
				}
				expected := &paginatorv1.PageQuery{Page: q.Page, Limit: q.Limit, LastId: q.LastID}
				if !proto.Equal(r.Query, expected) || r.Filter.GetActorUserId() != value(q.ActorUserID) || r.Filter.ActorService != q.ActorService || r.Filter.Action != q.Action || r.Filter.TargetType != q.TargetType || r.Filter.TargetId != q.TargetID {
					t.Error(r, q)
				}
				if (r.Filter.ActorUserId == nil) != (q.ActorUserID == nil) || (r.Filter.OccurredFrom == nil) != (q.OccurredFrom == nil) || (r.Filter.OccurredBefore == nil) != (q.OccurredBefore == nil) {
					t.Error("presence", r)
				}
				if q.OccurredFrom != nil && !r.Filter.OccurredFrom.AsTime().Equal(*q.OccurredFrom) {
					t.Error(r)
				}
				if q.OccurredBefore != nil && !r.Filter.OccurredBefore.AsTime().Equal(*q.OccurredBefore) {
					t.Error(r)
				}
				return shared.AuditLogResponse(), nil
			}}
			app := newApp(t, verifiedMe(t, &calls), sdk)
			req := request()
			req.URL.RawQuery = raw
			res, e := app.Test(req)
			body := testutils.ResponseBody(t, res, e)
			want, n := 400, 1
			if valid {
				want, n = 200, 2
			}
			if res.StatusCode != want || len(calls) != n || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.StatusCode, body, calls)
			}
		})
	}
}
func value(p *uint64) uint64 {
	if p == nil {
		return 0
	}
	return *p
}
func pages(t *testing.T) {
	for name, change := range shared.InvalidAuditCases() {
		t.Run(name, func(t *testing.T) {
			calls := []string{}
			sdk := &clientmocks.AuditLogService{List: func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
				calls = append(calls, "ListAuditLogs")
				r := shared.AuditLogResponse()
				change(r)
				return r, nil
			}}
			app := newApp(t, verifiedMe(t, &calls), sdk)
			res, e := app.Test(request())
			body := testutils.ResponseBody(t, res, e)
			if res.StatusCode != 500 || !strings.Contains(body, `"data":[]`) || len(calls) != 2 || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.StatusCode, body, calls)
			}
		})
	}
	calls := []string{}
	index := 0
	sdk := &clientmocks.AuditLogService{List: func(_ context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		calls = append(calls, "ListAuditLogs")
		index++
		out := shared.AuditLogResponse()
		if index > 1 && r.Query.LastId != "next+/=%" {
			t.Error(r)
		}
		out.Meta.Total = 9007199254740993
		out.Meta.HasNext = true
		out.NextCursor = "next+/=%"
		switch index {
		case 1:
			out.Items[0].SafeBefore = shared.AuditSnapshot()
			out.Items[0].SafeAfter = nil
		case 2:
			out.Items[0].ActorUserId = nil
			out.Items[0].SafeBefore = &auditv1.AuditSnapshot{}
			out.Items[0].SafeAfter = shared.AuditSnapshot()
		case 3:
			out.Items = nil
			out.Meta.Page = 99
			out.Meta.HasPrev = true
		}
		return out, nil
	}}
	app := newApp(t, verifiedMe(t, &calls), sdk)
	var next string
	for i := 1; i <= 3; i++ {
		req := request()
		q := req.URL.Query()
		q.Set("action", "UNKNOWN_ACTION")
		if i > 1 {
			q.Set("last_id", next)
		}
		req.URL.RawQuery = q.Encode()
		res, e := app.Test(req)
		body := testutils.ResponseBody(t, res, e)
		var env struct{ Data domain.Page }
		if json.Unmarshal([]byte(body), &env) != nil || res.StatusCode != 200 || env.Data.Total != 9007199254740993 || env.Data.Items == nil {
			t.Fatal(body)
		}
		next = env.Data.NextCursor
		switch i {
		case 1:
			if env.Data.Items[0].SafeBefore == nil || env.Data.Items[0].SafeAfter != nil {
				t.Fatal(body)
			}
		case 2:
			if env.Data.Items[0].ActorUserID != nil || env.Data.Items[0].SafeAfter.CountryCode == nil {
				t.Fatal(body)
			}
		case 3:
			if len(env.Data.Items) != 0 || env.Data.Page != 99 {
				t.Fatal(body)
			}
		}
	}
	if !reflect.DeepEqual(calls, []string{"Me", "ListAuditLogs", "Me", "ListAuditLogs", "Me", "ListAuditLogs"}) {
		t.Fatal(calls)
	}
}

func transportBudget(t *testing.T) {
	calls := []string{}
	sdk := &clientmocks.AuditLogService{List: func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		calls = append(calls, "ListAuditLogs")
		return shared.AuditLogResponse(), nil
	}}
	app := newApp(t, verifiedMe(t, &calls), sdk)
	if app.Config().ReadBufferSize != 4096 {
		t.Fatal("HTTP buffer changed")
	}
	for _, cursor := range []string{strings.Repeat("x", 4096), strings.Repeat("%25", 4096), strings.Repeat("x", 4097)} {
		req := request()
		req.URL.RawQuery = "last_id=" + cursor
		res, err := app.Test(req)
		// Fiber App.Test can report its request-header read failure directly rather
		// than return the server transport's HTTP 431. Neither is a handler result.
		if err == nil {
			if res == nil || res.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
				t.Fatal(res, err)
			}
			res.Body.Close()
		}
		if len(calls) != 0 {
			t.Fatal("oversized request dispatched", calls)
		}
	}
}
