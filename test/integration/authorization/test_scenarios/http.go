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
	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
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

const bearer = "Bearer evaluation-reader"

func request() *http.Request {
	r := httptest.NewRequest("GET", "/api/v1/me/access-evaluation?application_code=clm&permission_code=clm.doc.read", strings.NewReader(`{"application_code":"iam","user_id":99`))
	r.Header.Set("Authorization", bearer)
	r.Header.Set(locale.HTTPHeader, "id-ID")
	r.Header.Set("X-Service-Token", "browser-secret")
	r.Header.Set("Cookie", "__Secure-refresh=browser-refresh")
	r.Header["Version"] = []string{"bad", "bad"}
	r.Header["Idempotency-Key"] = []string{"bad", "bad"}
	r.Header.Set("If-None-Match", "*")
	return r
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "authority browser exact self and four business outcomes", Run: outcomes}, {Name: "query exact sources normalization and boundaries", Run: queries}, {Name: "whole malformed response rejection and fresh same-version decisions", Run: fresh}, {Name: "oversized existing transport rejects before RPC", Run: transportBudget}, {Name: "safe stage errors statuses retry and context", Run: failures}, {Name: "localized structured registered and fallback matrix", Run: localizedErrors}}
}
func me(t *testing.T, calls *[]string) *mocks.Service {
	t.Helper()
	return &mocks.Service{MeFunc: func(c context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*userv1.UserData, error) {
		*calls = append(*calls, "Me")
		md, _ := metadata.FromOutgoingContext(c)
		if !reflect.DeepEqual(md.Get("authorization"), []string{bearer}) {
			t.Error(md)
		}
		u := shared.MeUserData()
		u.RoleCodes = nil
		u.RoleNames = nil
		u.Permissions = nil
		u.Version = 1
		return u, nil
	}}
}
func outcomes(t *testing.T) {
	for _, mode := range []string{"missing permission", "allowed", "inactive", "access required", "unknown application", "unknown permission", "revoked access", "business only", "false map allowed", "true map denied", "restricted", "restricted invalid query", "Me failure", "method denied", "namespace denied", "current session denied", "nil result", "missing bearer", "cookie only", "allowed origin", "denied origin", "preflight", "HEAD", "unversioned", "users target", "users me", "bulk", "POST"} {
		t.Run(mode, func(t *testing.T) {
			calls := []string{}
			user := me(t, &calls)
			base := user.MeFunc
			user.MeFunc = func(c context.Context, r *emptypb.Empty, o ...grpc.CallOption) (*userv1.UserData, error) {
				u, e := base(c, r, o...)
				if mode == "Me failure" {
					return nil, status.Error(codes.Unauthenticated, "private-sentinel")
				}
				u.MustChangePassword = mode == "restricted" || mode == "restricted invalid query"
				if mode == "false map allowed" {
					u.Permissions = map[string]bool{"clm.doc.read": false}
				}
				if mode == "true map denied" {
					u.Permissions = map[string]bool{"clm.doc.read": true}
				}
				return u, e
			}
			md := metadata.Pairs("authorization", "Bearer parent", "x-request-id", "evaluation-http", "version", "88", "idempotency-key", "ignored")
			parent := metadata.NewOutgoingContext(context.Background(), md)
			sdk := &clientmocks.AccessEvaluationService{Evaluate: func(c context.Context, r *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
				calls = append(calls, "EvaluateAccess")
				actual, _ := metadata.FromOutgoingContext(c)
				if actual.Get("authorization")[0] != bearer || actual.Get("x-request-id")[0] != "evaluation-http" || len(actual.Get("version")) != 0 || len(actual.Get("idempotency-key")) != 0 || len(actual.Get("x-service-token")) != 0 {
					t.Error(actual)
				}
				if mode == "method denied" || mode == "namespace denied" {
					return nil, status.Error(codes.PermissionDenied, "private-sentinel")
				}
				if mode == "current session denied" {
					return nil, status.Error(codes.Unauthenticated, "private-sentinel")
				}
				if mode == "nil result" {
					return nil, nil
				}
				out := shared.AccessDecisionResponse(17)
				switch mode {
				case "allowed", "false map allowed":
					out.Allowed = true
					out.Reason = 1
				case "inactive":
					out.Reason = 3
				case "access required", "revoked access":
					out.Reason = 4
				}
				wantApp, wantPermission := "clm", "clm.doc.read"
				if mode == "unknown application" {
					wantApp, wantPermission = "unknown", "unknown.doc.read"
				}
				if r.ApplicationCode != wantApp || r.PermissionCode != wantPermission {
					t.Error(r)
				}
				return out, nil
			}}
			app := newApp(t, user, sdk, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
			req := request()
			want, n := 200, 2
			switch mode {
			case "restricted":
				want, n = 403, 1
			case "restricted invalid query":
				want, n = 403, 1
				req.URL.RawQuery = "application_code=BAD"
			case "Me failure":
				want, n = 401, 1
			case "method denied", "namespace denied":
				want = 403
			case "current session denied":
				want = 401
			case "nil result":
				want = 500
			case "missing bearer", "cookie only":
				req.Header.Del("Authorization")
				want, n = 401, 0
			case "allowed origin":
				req.Header.Set("Origin", shared.BrowserOrigin)
			case "denied origin":
				req.Header.Set("Origin", "https://evil.test")
				want, n = 403, 0
			case "preflight":
				req.Method = "OPTIONS"
				req.Header.Set("Origin", shared.BrowserOrigin)
				req.Header.Set("Access-Control-Request-Method", "GET")
				want, n = 204, 0
			case "HEAD":
				req.Method = "HEAD"
			case "unversioned":
				req.URL.Path = "/me/access-evaluation"
				want, n = 404, 0
			case "users target":
				req.URL.Path = "/api/v1/users/17/access-evaluation"
				want, n = 404, 0
			case "users me":
				req.URL.Path = "/api/v1/users/me/access-evaluation"
				want, n = 404, 0
			case "bulk":
				req.URL.Path += "/bulk"
				want, n = 404, 1
			case "POST":
				req.Method = "POST"
				want, n = 500, 1
			case "unknown application":
				req.URL.RawQuery = "application_code=unknown&permission_code=unknown.doc.read"
			}
			res, e := app.Test(req)
			body := testutils.ResponseBody(t, res, e)
			if res.StatusCode != want || len(calls) != n || len(res.Cookies()) != 0 {
				t.Fatal(mode, res.StatusCode, want, calls, body)
			}
			if req.URL.Path == "/api/v1/me/access-evaluation" && res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.Header)
			}
			if n == 2 && !reflect.DeepEqual(calls, []string{"Me", "EvaluateAccess"}) {
				t.Fatal(calls)
			}
			if want == 200 && mode != "HEAD" {
				expected := shared.AccessDecisionBody
				switch mode {
				case "allowed", "false map allowed":
					expected = strings.Replace(expected, `"allowed":false,"reason":"PERMISSION_MISSING"`, `"allowed":true,"reason":"ALLOWED"`, 1)
				case "inactive":
					expected = strings.Replace(expected, "PERMISSION_MISSING", "APPLICATION_INACTIVE", 1)
				case "access required", "revoked access":
					expected = strings.Replace(expected, "PERMISSION_MISSING", "APPLICATION_ACCESS_REQUIRED", 1)
				}
				if body != expected {
					t.Fatal(body, expected)
				}
			}
			if mode == "HEAD" && body != "" {
				t.Fatal(body)
			}
			if strings.Contains(body, "private-sentinel") || strings.Contains(body, "browser-secret") || strings.Contains(body, "browser-refresh") {
				t.Fatal(body)
			}
			after, _ := metadata.FromOutgoingContext(parent)
			if !reflect.DeepEqual(after, md) {
				t.Fatal("parent mutation")
			}
		})
	}
}
func queries(t *testing.T) {
	cases := []struct {
		raw             string
		valid           bool
		app, permission string
	}{{"", false, "", ""}, {"application_code=clm&permission_code=clm.doc.read", true, "clm", "clm.doc.read"}, {"application_code=%E2%80%83clm%C2%A0&permission_code=%09clm.doc.status.update%20", true, "clm", "clm.doc.status.update"}, {"application%5fcode=clm&permission_code=clm%2Edoc%2Eread&user_id=99&sid=forged&namespace=iam&fields=private&sort=id", true, "clm", "clm.doc.read"}, {"application_code=iam&permission_code=iam.user.status.update", true, "iam", "iam.user.status.update"}, {"application_code=&permission_code=clm.doc.read", false, "", ""}, {"application_code=clm&permission_code=", false, "", ""}, {"application_code=CLM&permission_code=clm.doc.read", false, "", ""}, {"application_code=clm&permission_code=iam.doc.read", false, "", ""}, {"application_code=%2563lm&permission_code=clm.doc.read", false, "", ""}, {"application_code=clm&permission_code=clm.doc.*", false, "", ""}, {"application_code=clm&permission_code=clm.doc%00read", false, "", ""}, {"application_code=clm&permission_code=%FF", false, "", ""}, {"application_code=clm&permission_code=clm.read", false, "", ""}, {"application_code=clm&permission_code=clm.doc.read&application%5fcode=clm", false, "", ""}, {"application_code=clm&permission_code=clm.doc.read&permission_code=clm.doc.read", false, "", ""}}
	a := strings.Repeat("a", 50)
	p := a + "." + strings.Repeat("b", 97) + ".r"
	cases = append(cases, struct {
		raw             string
		valid           bool
		app, permission string
	}{"application_code=" + a + "&permission_code=" + p, true, a, p}, struct {
		raw             string
		valid           bool
		app, permission string
	}{"application_code=" + a + "&permission_code=" + p + "x", false, "", ""})
	for i, tc := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			calls := []string{}
			sdk := &clientmocks.AccessEvaluationService{Evaluate: func(_ context.Context, r *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
				calls = append(calls, "EvaluateAccess")
				if r.ApplicationCode != tc.app || r.PermissionCode != tc.permission {
					t.Error(r)
				}
				return shared.AccessDecisionResponse(17), nil
			}}
			app := newApp(t, me(t, &calls), sdk)
			req := request()
			req.URL.RawQuery = tc.raw
			res, e := app.Test(req)
			body := testutils.ResponseBody(t, res, e)
			want, n := 400, 1
			if tc.valid {
				want, n = 200, 2
			}
			if res.StatusCode != want || len(calls) != n || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal(res.StatusCode, body, calls)
			}
		})
	}
}
func fresh(t *testing.T) {
	for name, change := range shared.InvalidAccessDecisionCases() {
		t.Run(name, func(t *testing.T) {
			calls := []string{}
			sdk := &clientmocks.AccessEvaluationService{Evaluate: func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
				calls = append(calls, "EvaluateAccess")
				out := shared.AccessDecisionResponse(17)
				change(out)
				return out, nil
			}}
			app := newApp(t, me(t, &calls), sdk)
			res, e := app.Test(request())
			body := testutils.ResponseBody(t, res, e)
			if res.StatusCode != 500 || len(calls) != 2 || !strings.Contains(body, `"data":[]`) {
				t.Fatal(res.StatusCode, body, calls)
			}
		})
	}
	calls := []string{}
	index := 0
	sdk := &clientmocks.AccessEvaluationService{Evaluate: func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
		calls = append(calls, "EvaluateAccess")
		index++
		out := shared.AccessDecisionResponse(17)
		out.Reason = authorizationv1.AccessDecisionReason(index)
		out.Allowed = index == 1
		return out, nil
	}}
	app := newApp(t, me(t, &calls), sdk)
	for i := 1; i <= 4; i++ {
		res, e := app.Test(request())
		body := testutils.ResponseBody(t, res, e)
		var env struct{ Data domain.Decision }
		if json.Unmarshal([]byte(body), &env) != nil || res.StatusCode != 200 || env.Data.UserVersion != "9007199254740993" || env.Data.Allowed != (i == 1) {
			t.Fatal(body)
		}
	}
	if !reflect.DeepEqual(calls, []string{"Me", "EvaluateAccess", "Me", "EvaluateAccess", "Me", "EvaluateAccess", "Me", "EvaluateAccess"}) {
		t.Fatal(calls)
	}
}
func transportBudget(t *testing.T) {
	calls := []string{}
	app := newApp(t, me(t, &calls), &clientmocks.AccessEvaluationService{})
	if app.Config().ReadBufferSize != 4096 {
		t.Fatal("buffer changed")
	}
	r := request()
	r.URL.RawQuery = "application_code=" + strings.Repeat("%20", 5000) + "clm&permission_code=clm.doc.read"
	res, e := app.Test(r)
	if e == nil {
		if res.StatusCode != 431 {
			t.Fatal(res.StatusCode)
		}
		res.Body.Close()
	}
	if len(calls) != 0 {
		t.Fatal(calls)
	}
}
