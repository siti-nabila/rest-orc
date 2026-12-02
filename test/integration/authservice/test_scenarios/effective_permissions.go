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

func effectiveWireMethod(self bool) string {
	if self {
		return userv1.UserService_GetMyEffectivePermissions_FullMethodName
	}
	return userv1.UserService_GetUserEffectivePermissions_FullMethodName
}
func effectiveWireRequest(self bool) *http.Request {
	path := "/api/v1/users/00023/effective-permissions"
	if self {
		path = "/api/v1/me/effective-permissions"
	}
	req := httptest.NewRequest("GET", path+"?application_code=%E2%80%83sales%C2%A0&user_id=99&namespace=forged&page=bad&fields=password", strings.NewReader("{"))
	req.Header.Set("Authorization", userBearer)
	req.Header.Set("Origin", shared.BrowserOrigin)
	req.Header.Set(locale.HTTPHeader, "id-ID")
	req.Header.Set("X-Service-Token", browserToken)
	req.Header["Version"] = []string{"bad", "duplicate"}
	req.Header["Idempotency-Key"] = []string{"é", "duplicate"}
	return req
}

func effectiveWireOutcomes(t *testing.T) {
	modes := []string{"success", "max version", "empty", "PENDING", "SUSPENDED", "DEACTIVATED", "unknown application", "disabled application", "Me failure", "restricted", "missing grant", "method denied", "IAM denied", "namespace denied", "current authority denied", "not found", "dependency", "409", "429", "503", "conflicting service token", "empty result", "missing bearer", "preflight", "denied origin", "HEAD"}
	for name := range shared.InvalidEffectivePermissionsCases() {
		modes = append(modes, "malformed/"+name)
	}
	for _, self := range []bool{true, false} {
		for _, mode := range modes {
			t.Run(map[bool]string{true: "self", false: "target"}[self]+"/"+mode, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					cfg := secureConfig(t)
					want, n := 200, 2
					target := uint64(23)
					if self {
						target = 17
					}
					switch mode {
					case "Me failure":
						want, n = 401, 1
					case "restricted":
						want, n = 403, 1
					case "missing grant":
						if !self {
							want, n = 403, 1
						}
					case "method denied", "IAM denied", "namespace denied", "current authority denied":
						want = 403
					case "not found":
						want = 404
					case "dependency", "503":
						want = 503
					case "409":
						want = 409
					case "429":
						want = 429
					case "conflicting service token":
						want, n = 401, 0
					case "empty result":
						want = 500
					case "missing bearer":
						want, n = 401, 0
					case "preflight":
						want, n = 204, 0
					case "denied origin":
						want, n = 403, 0
					case "PENDING", "SUSPENDED", "DEACTIVATED":
						if self {
							want = 500
						}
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
							u.Permissions = map[string]bool{"iam.user.read": true}
							u.RoleCodes = nil
							u.RoleNames = nil
							if mode == "missing grant" {
								u.Permissions = nil
							}
							u.MustChangePassword = mode == "restricted"
							return u, nil
						}
						if info.FullMethod != effectiveWireMethod(self) {
							t.Error("wrong method", info.FullMethod)
						}
						switch mode {
						case "method denied", "IAM denied", "namespace denied", "current authority denied":
							return nil, status.Error(codes.PermissionDenied, "private-sentinel")
						case "not found":
							return nil, status.Error(codes.NotFound, "private-sentinel")
						case "dependency":
							return nil, status.Error(codes.Unavailable, "private-sentinel")
						case "409", "429", "503":
							return nil, testutils.ServiceFieldError(t, want)
						case "empty result":
							return &userv1.GetEffectivePermissionsResponse{}, nil
						}
						if mode == "success" || mode == "HEAD" || mode == "missing grant" {
							return next(c, r)
						}
						out := shared.EffectivePermissionsResponse(target)
						switch mode {
						case "max version":
							out.Version = 9223372036854775807
						case "empty", "unknown application", "disabled application":
							out.Permissions = nil
						case "PENDING", "SUSPENDED", "DEACTIVATED":
							out.UserStatus = mode
						}
						if change := shared.InvalidEffectivePermissionsCases()[strings.TrimPrefix(mode, "malformed/")]; strings.HasPrefix(mode, "malformed/") && change != nil {
							change(out)
						}
						return out, nil
					})
					defer h.close(t)
					// Guards must not trigger a lazy connection or a wire call.
					if _, err := h.client.GetMyEffectivePermissions(nil, &userv1.GetMyEffectivePermissionsRequest{}); err == nil {
						t.Fatal("nil context")
					}
					if _, err := h.client.GetUserEffectivePermissions(context.Background(), nil); err == nil {
						t.Fatal("nil request")
					}
					md := metadata.Pairs("x-request-id", "effective-wire", "authorization", "Bearer parent", "version", "88", "idempotency-key", "inherited")
					if mode == "conflicting service token" {
						md.Set("x-service-token", "conflicting")
					}
					parent, cancel := context.WithTimeout(metadata.NewOutgoingContext(context.Background(), md), time.Second)
					defer cancel()
					app := shared.NewApp(t, h.client, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
					req := effectiveWireRequest(self)
					filter := "sales"
					if mode == "unknown application" {
						filter = "unknown"
					}
					if mode == "disabled application" {
						filter = "disabled"
					}
					if filter != "sales" {
						q := req.URL.Query()
						q.Set("application_code", filter)
						req.URL.RawQuery = q.Encode()
					}
					switch mode {
					case "missing bearer":
						req.Header.Del("Authorization")
					case "preflight":
						req.Method = "OPTIONS"
						req.Header.Set("Access-Control-Request-Method", "GET")
					case "denied origin":
						req.Header.Set("Origin", "https://evil.test")
					case "HEAD":
						req.Method = "HEAD"
					}
					res, err := app.Test(req, fiber.TestConfig{})
					body := testutils.ResponseBody(t, res, err)
					if res.StatusCode != want || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
						t.Fatal(mode, res.StatusCode, want, body)
					}
					calls, dials := h.snapshot()
					if len(calls) != n || n > 0 && dials != 1 {
						t.Fatal("calls/dials", len(calls), n, dials)
					}
					deadline, _ := parent.Deadline()
					for i, c := range calls {
						method := userv1.UserService_Me_FullMethodName
						if i == 1 {
							method = effectiveWireMethod(self)
						}
						if c.method != method || c.tls != tls.VersionTLS13 || c.deadline.IsZero() || c.deadline.After(deadline) {
							t.Fatal("method/TLS/deadline")
						}
						assertMetadata(t, c.metadata, "x-service-token", cfg.ServiceToken)
						assertMetadata(t, c.metadata, "authorization", userBearer)
						assertMetadata(t, c.metadata, "x-request-id", "effective-wire")
						assertMetadata(t, c.metadata, locale.MetadataKey, "id-ID")
						if i == 1 {
							if len(c.metadata.Get("version")) != 0 || len(c.metadata.Get("idempotency-key")) != 0 {
								t.Fatal("mutation metadata")
							}
							if self {
								if !proto.Equal(c.request.(*userv1.GetMyEffectivePermissionsRequest), &userv1.GetMyEffectivePermissionsRequest{ApplicationCode: filter}) {
									t.Fatal(c.request)
								}
							} else if !proto.Equal(c.request.(*userv1.GetUserEffectivePermissionsRequest), &userv1.GetUserEffectivePermissionsRequest{UserId: 23, ApplicationCode: filter}) {
								t.Fatal(c.request)
							}
						}
						for _, key := range []string{"namespace", "user_id", "cookie"} {
							if len(c.metadata.Get(key)) != 0 {
								t.Fatal("browser authority", key)
							}
						}
					}
					if want == 200 && mode != "HEAD" {
						expected := shared.EffectivePermissionsBody
						if self {
							expected = strings.Replace(expected, `"user_id":23`, `"user_id":17`, 1)
						}
						switch mode {
						case "max version":
							expected = strings.Replace(expected, "9007199254740993", "9223372036854775807", 1)
						case "PENDING", "SUSPENDED", "DEACTIVATED":
							expected = strings.Replace(expected, `"user_status":"ACTIVE"`, `"user_status":"`+mode+`"`, 1)
						case "empty", "unknown application", "disabled application":
							expected = strings.Split(expected, `"permissions":`)[0] + `"permissions":[]}}`
						}
						if body != expected {
							t.Fatal(body, expected)
						}
					} else if want != 200 && want != 204 && !strings.Contains(body, `"data":[]`) {
						t.Fatal(body)
					}
					if mode == "409" || mode == "429" || mode == "503" {
						testutils.AssertServiceErrorResponse(t, res, body, want)
					}
					assertNoSecrets(t, body, cfg.ServiceToken)
					if strings.Contains(body, "private-sentinel") {
						t.Fatal("private failure")
					}
					after, _ := metadata.FromOutgoingContext(parent)
					if !reflect.DeepEqual(after, md) {
						t.Fatal("parent mutation")
					}
				})
			})
		}
	}
}
