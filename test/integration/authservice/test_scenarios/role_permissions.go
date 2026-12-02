package test_scenarios

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gofiber/fiber/v3"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func rolePermissionReplacementWireRequest(_ string) *http.Request {
	req := httptest.NewRequest("PUT", "/api/v1/roles/10/permissions?namespace=forged", strings.NewReader(shared.RolePermissionReplacementBody))
	req.Header.Set("Authorization", userBearer)
	req.Header.Set("Origin", shared.BrowserOrigin)
	req.Header.Set(locale.HTTPHeader, "id-ID")
	req.Header.Set("X-Service-Token", browserToken)
	req.Header.Set("Version", "9007199254740993")
	req.Header.Set("Idempotency-Key", "key,  1")
	return req
}

func rolePermissionReplacementWireOutcomes(t *testing.T) {
	for _, mode := range []string{"success", "old constructor", "disabled business application", "clear", "missing key", "no-op", "replay", "current denied", "method denied", "IAM denied", "Me failure", "restricted", "missing grant", "invalid input", "zero target", "invalid status", "wrong target", "not found", "409", "429", "503", "conflicting service token", "missing bearer"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := secureConfig(t)
				want, n := 200, 2
				switch mode {
				case "current denied", "method denied", "IAM denied":
					want = 403
				case "Me failure":
					want, n = 401, 1
				case "restricted", "missing grant":
					want, n = 403, 1
				case "invalid input", "missing key":
					want, n = 400, 1
				case "zero target", "invalid status", "wrong target":
					want = 500
				case "not found":
					want = 404
				case "409":
					want = 409
				case "429":
					want = 429
				case "503":
					want = 503
				case "conflicting service token", "missing bearer":
					want, n = 401, 0
				}
				h := newTransport(t, cfg, defaultServerTLS(t), func(c context.Context, r any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
					if info.FullMethod == userv1.UserService_Me_FullMethodName {
						if mode == "Me failure" {
							return nil, status.Error(codes.Unauthenticated, "private-sentinel")
						}
						u := shared.MeUserData()
						u.RoleCodes = nil
						u.RoleNames = nil
						u.Permissions = map[string]bool{"iam.role.permission.update": mode != "missing grant"}
						u.MustChangePassword = mode == "restricted"
						return u, nil
					}
					if info.FullMethod != rolev1.RoleService_ReplaceRolePermissions_FullMethodName {
						t.Error(info.FullMethod)
					}
					switch mode {
					case "current denied", "method denied", "IAM denied":
						return nil, status.Error(codes.PermissionDenied, "private-sentinel")
					case "not found":
						return nil, status.Error(codes.NotFound, "private-sentinel")
					case "409", "429", "503":
						return nil, testutils.ServiceFieldError(t, want)
					}
					if mode == "zero target" || mode == "invalid status" || mode == "wrong target" || mode == "no-op" || mode == "replay" {
						out := shared.ReplacedRolePermissions(r.(*rolev1.ReplaceRolePermissionsRequest))
						switch mode {
						case "zero target":
							out.Role.Id = 0
						case "invalid status":
							out.Role.Status = "UNKNOWN"
						case "wrong target":
							out.Role.Id++
						case "no-op", "replay":
							out.Changed = false
						}
						if mode == "replay" {
							out.Role.Version = 2
						}
						return out, nil
					}
					return next(c, r)
				})
				defer h.close(t)
				if mode == "old constructor" {
					var e error
					h.client, e = authservice.New(h.connection)
					if e != nil {
						t.Fatal(e)
					}
				}
				md := metadata.Pairs("x-request-id", "update-wire", "authorization", "Bearer parent", "version", "old", "idempotency-key", "old")
				if mode == "conflicting service token" {
					md.Set("x-service-token", "conflict")
				}
				parent, cancel := context.WithTimeout(metadata.NewOutgoingContext(context.Background(), md), time.Second)
				defer cancel()
				app := shared.NewApp(t, h.client, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
				req := rolePermissionReplacementWireRequest("update")
				expected := &rolev1.ReplaceRolePermissionsRequest{RoleId: 10, ExpectedRoleVersion: proto.Uint64(9007199254740993), Permissions: &rolev1.PermissionSet{Codes: []string{"clm.contract.read"}}, Reason: "调整审核权限"}
				if mode == "missing bearer" {
					req.Header.Del("Authorization")
				}
				if mode == "missing key" {
					req.Header.Del("Idempotency-Key")
				}
				if mode == "clear" {
					body := `{"permissions":{"codes":[]},"reason":" 调整审核权限 "}`
					expected.Permissions = &rolev1.PermissionSet{}
					req.Body = io.NopCloser(strings.NewReader(body))
					req.ContentLength = int64(len(body))
				}
				if mode == "invalid input" {
					req.Body = http.NoBody
					req.ContentLength = 0
				}
				res, err := app.Test(req, fiber.TestConfig{})
				body := testutils.ResponseBody(t, res, err)
				calls, dials := h.snapshot()
				if res.StatusCode != want || len(calls) != n || n > 0 && dials != 1 || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
					t.Fatal(mode, res.StatusCode, want, body, len(calls), dials)
				}
				deadline, _ := parent.Deadline()
				for i, c := range calls {
					method := userv1.UserService_Me_FullMethodName
					if i == 1 {
						method = rolev1.RoleService_ReplaceRolePermissions_FullMethodName
					}
					if c.method != method || c.tls != tls.VersionTLS13 || c.deadline.IsZero() || c.deadline.After(deadline) {
						t.Fatal("method TLS deadline", c)
					}
					assertMetadata(t, c.metadata, "x-service-token", cfg.ServiceToken)
					assertMetadata(t, c.metadata, "authorization", userBearer)
					assertMetadata(t, c.metadata, "x-request-id", "update-wire")
					assertMetadata(t, c.metadata, locale.MetadataKey, "id-ID")
					if i == 1 {
						if c.request.(*rolev1.ReplaceRolePermissionsRequest).Permissions == nil || c.request.(*rolev1.ReplaceRolePermissionsRequest).ExpectedRoleVersion == nil || c.request.(*rolev1.ReplaceRolePermissionsRequest).ProtoReflect().Descriptor().Fields().Len() != 4 || !proto.Equal(c.request.(*rolev1.ReplaceRolePermissionsRequest), expected) || len(c.metadata.Get("version")) != 0 {
							t.Fatal(c.request, c.metadata)
						}
						keys := []string{"key,  1"}
						if mode == "missing key" {
							keys = nil
						}
						if !reflect.DeepEqual(c.metadata.Get("idempotency-key"), keys) {
							t.Fatal(c.metadata)
						}
					}
					for _, key := range []string{"namespace", "application_code", "user_id", "cookie"} {
						if len(c.metadata.Get(key)) != 0 {
							t.Fatal("caller claim", key)
						}
					}
				}
				if want == 200 {
					changed := `"changed":true`
					if mode == "no-op" || mode == "replay" {
						changed = `"changed":false`
					}
					version := `"version":"9007199254740993"`
					if mode == "replay" {
						version = `"version":"2"`
					}
					if !strings.Contains(body, changed) || !strings.Contains(body, version) || !strings.Contains(body, `"permissions"`) || strings.Contains(body, "调整审核权限") {
						t.Fatal(body)
					}
				} else if !strings.Contains(body, `"data":[]`) {
					t.Fatal(body)
				}
				if mode == "409" || mode == "429" || mode == "503" {
					testutils.AssertServiceErrorResponse(t, res, body, want)
				}
				assertNoSecrets(t, body, cfg.ServiceToken)
				if strings.Contains(body, "private-sentinel") {
					t.Fatal(body)
				}
				after, _ := metadata.FromOutgoingContext(parent)
				if !reflect.DeepEqual(after, md) {
					t.Fatal("parent mutation")
				}
			})
		})
	}
}
