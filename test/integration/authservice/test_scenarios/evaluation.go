package test_scenarios

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gofiber/fiber/v3"
	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func evaluationWireRequest() *http.Request {
	r := httptest.NewRequest("GET", "/api/v1/me/access-evaluation?application_code=%E2%80%83clm%C2%A0&permission_code=%20clm.document.status.update%20&user_id=99&sid=forged&namespace=iam&fields=private", strings.NewReader("{"))
	r.Header.Set("Authorization", userBearer)
	r.Header.Set("Origin", shared.BrowserOrigin)
	r.Header.Set(locale.HTTPHeader, "id-ID")
	r.Header.Set("X-Service-Token", browserToken)
	r.Header["Version"] = []string{"bad", "duplicate"}
	r.Header["Idempotency-Key"] = []string{"bad", "duplicate"}
	r.Header.Set("If-None-Match", "*")
	return r
}
func evaluationWireOutcomes(t *testing.T) {
	modes := []string{"success", "allowed", "inactive", "access required", "unknown application", "unknown permission", "revoked access", "HEAD", "max version", "empty map", "false map", "true map denied", "restricted", "Me failure", "method denied", "namespace denied", "current session denied", "bad input", "storage", "finalization", "quota", "empty response", "missing bearer", "cookie only", "preflight", "denied origin", "no origin", "conflicting service token"}
	for n := range shared.InvalidAccessDecisionCases() {
		modes = append(modes, "malformed/"+n)
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := secureConfig(t)
				want, n := 200, 2
				switch mode {
				case "restricted":
					want, n = 403, 1
				case "Me failure":
					want, n = 401, 1
				case "method denied", "namespace denied":
					want = 403
				case "current session denied":
					want = 401
				case "bad input":
					want = 400
				case "storage", "empty response":
					want = 500
				case "finalization":
					want = 503
				case "quota":
					want = 429
				case "missing bearer", "cookie only", "conflicting service token":
					want, n = 401, 0
				case "preflight":
					want, n = 204, 0
				case "denied origin":
					want, n = 403, 0
				}
				if strings.HasPrefix(mode, "malformed/") {
					want = 500
				}
				h := newTransport(t, cfg, defaultServerTLS(t), func(c context.Context, r any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
					if info.FullMethod == userv1.UserService_Me_FullMethodName {
						if mode == "Me failure" {
							return nil, status.Error(codes.Unauthenticated, "private-sentinel")
						}
						u := shared.MeUserData()
						u.Version = 1
						u.RoleCodes = nil
						u.RoleNames = nil
						u.Permissions = nil
						if mode == "false map" {
							u.Permissions = map[string]bool{"clm.document.status.update": false}
						}
						if mode == "true map denied" {
							u.Permissions = map[string]bool{"clm.document.status.update": true}
						}
						u.MustChangePassword = mode == "restricted"
						return u, nil
					}
					if info.FullMethod != authorizationv1.AuthorizationService_EvaluateAccess_FullMethodName {
						t.Error(info.FullMethod)
					}
					switch mode {
					case "method denied", "namespace denied":
						return nil, status.Error(codes.PermissionDenied, "private-sentinel")
					case "current session denied":
						return nil, status.Error(codes.Unauthenticated, "private-sentinel")
					case "bad input":
						return nil, status.Error(codes.InvalidArgument, "private-sentinel")
					case "storage":
						return nil, status.Error(codes.Internal, "private-sentinel")
					case "finalization":
						return nil, status.Error(codes.Unavailable, "private-sentinel")
					case "quota":
						return nil, testutils.ServiceFieldError(t, 429)
					case "empty response":
						return &authorizationv1.EvaluateAccessResponse{}, nil
					}
					if mode == "success" || mode == "HEAD" || mode == "no origin" {
						return next(c, r)
					}
					out := shared.AccessDecisionResponse(17)
					switch mode {
					case "allowed", "empty map", "false map":
						out.Allowed = true
						out.Reason = 1
					case "inactive":
						out.Reason = 3
					case "access required", "revoked access":
						out.Reason = 4
					case "max version":
						out.UserVersion = 9223372036854775807
					}
					if f := shared.InvalidAccessDecisionCases()[strings.TrimPrefix(mode, "malformed/")]; strings.HasPrefix(mode, "malformed/") && f != nil {
						f(out)
					}
					return out, nil
				})
				defer h.close(t)
				if _, e := h.client.EvaluateAccess(nil, &authorizationv1.EvaluateAccessRequest{}); e == nil {
					t.Fatal("nilctx")
				}
				if _, e := h.client.EvaluateAccess(context.Background(), nil); e == nil {
					t.Fatal("nilreq")
				}
				md := metadata.Pairs("authorization", "Bearer parent", "x-request-id", "evaluation-wire", "version", "7", "idempotency-key", "ignored")
				if mode == "conflicting service token" {
					md.Set("x-service-token", "conflicting")
				}
				parent, cancel := context.WithTimeout(metadata.NewOutgoingContext(context.Background(), md), time.Second)
				defer cancel()
				app := shared.NewApp(t, h.client, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
				req := evaluationWireRequest()
				switch mode {
				case "HEAD":
					req.Method = "HEAD"
				case "missing bearer", "cookie only":
					req.Header.Del("Authorization")
					req.Header.Set("Cookie", "__Secure-refresh=forged")
				case "preflight":
					req.Method = "OPTIONS"
					req.Header.Set("Access-Control-Request-Method", "GET")
				case "denied origin":
					req.Header.Set("Origin", "https://evil.test")
				case "no origin":
					req.Header.Del("Origin")
				}
				res, e := app.Test(req, fiber.TestConfig{})
				body := testutils.ResponseBody(t, res, e)
				if res.StatusCode != want || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
					t.Fatal(res.StatusCode, want, body)
				}
				calls, dials := h.snapshot()
				if len(calls) != n || n > 0 && dials != 1 || n == 0 && mode != "conflicting service token" && dials != 0 {
					t.Fatal(len(calls), n, dials)
				}
				deadline, _ := parent.Deadline()
				for i, c := range calls {
					method := userv1.UserService_Me_FullMethodName
					if i == 1 {
						method = authorizationv1.AuthorizationService_EvaluateAccess_FullMethodName
					}
					if c.method != method || c.tls != tls.VersionTLS13 || c.deadline.IsZero() || c.deadline.After(deadline) {
						t.Fatal(c)
					}
					assertMetadata(t, c.metadata, "x-service-token", cfg.ServiceToken)
					assertMetadata(t, c.metadata, "authorization", userBearer)
					assertMetadata(t, c.metadata, "x-request-id", "evaluation-wire")
					assertMetadata(t, c.metadata, locale.MetadataKey, "id-ID")
					if i == 1 {
						if len(c.metadata.Get("version")) != 0 || len(c.metadata.Get("idempotency-key")) != 0 {
							t.Fatal(c.metadata)
						}
						if !proto.Equal(c.request.(*authorizationv1.EvaluateAccessRequest), &authorizationv1.EvaluateAccessRequest{ApplicationCode: "clm", PermissionCode: "clm.document.status.update"}) {
							t.Fatal(c.request)
						}
					}
					for _, key := range []string{"cookie", "namespace", "user_id", "sid"} {
						if len(c.metadata.Get(key)) != 0 {
							t.Fatal(key)
						}
					}
				}
				if want == 200 && mode != "HEAD" {
					expected := shared.AccessDecisionBody
					switch mode {
					case "allowed", "empty map", "false map":
						expected = strings.Replace(expected, `"allowed":false,"reason":"PERMISSION_MISSING"`, `"allowed":true,"reason":"ALLOWED"`, 1)
					case "inactive":
						expected = strings.Replace(expected, "PERMISSION_MISSING", "APPLICATION_INACTIVE", 1)
					case "access required", "revoked access":
						expected = strings.Replace(expected, "PERMISSION_MISSING", "APPLICATION_ACCESS_REQUIRED", 1)
					case "max version":
						expected = strings.Replace(expected, "9007199254740993", "9223372036854775807", 1)
					}
					if body != expected {
						t.Fatal(body, expected)
					}
				}
				if mode == "HEAD" && body != "" {
					t.Fatal(body)
				}
				if want != 200 && want != 204 && !strings.Contains(body, `"data":[]`) {
					t.Fatal(body)
				}
				if mode == "quota" {
					testutils.AssertServiceErrorResponse(t, res, body, 429)
				}
				if strings.Contains(body, "private-sentinel") {
					t.Fatal(body)
				}
				assertNoSecrets(t, body, cfg.ServiceToken)
				after, _ := metadata.FromOutgoingContext(parent)
				if !reflect.DeepEqual(after, md) {
					t.Fatal("parent mutated")
				}
			})
		})
	}
}
