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
	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func auditWireRequest() *http.Request {
	r := httptest.NewRequest("GET", "/api/v1/audit-logs?page=000&limit=000&last_id=%20%2525%2B%2F%3D%20&actor_user_id=00017&actor_service=%E2%80%83Service%C2%A0&action=UNKNOWN_*&target_type=USER&target_id=historical-23&occurred_from=2026-11-10T15:00:00.123456789%2B07:00&occurred_before=2026-11-10T08:00:00.123456790Z&namespace=forged&user_id=99", strings.NewReader("{"))
	r.Header.Set("Authorization", userBearer)
	r.Header.Set("Origin", shared.BrowserOrigin)
	r.Header.Set(locale.HTTPHeader, "id-ID")
	r.Header.Set("X-Service-Token", browserToken)
	r.Header["Version"] = []string{"bad", "duplicate"}
	r.Header["Idempotency-Key"] = []string{"bad", "duplicate"}
	return r
}
func auditWireOutcomes(t *testing.T) {
	modes := []string{"success", "HEAD", "empty", "snapshot", "service only", "user only", "missing grant", "restricted", "Me failure", "method denied", "IAM denied", "current authority denied", "invalid cursor", "storage", "finalization", "quota", "nil metadata", "missing bearer", "cookie only", "preflight", "denied origin", "no origin", "conflicting service token"}
	for n := range shared.InvalidAuditCases() {
		modes = append(modes, "malformed/"+n)
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := secureConfig(t)
				want, n := 200, 2
				switch mode {
				case "missing grant", "restricted":
					want, n = 403, 1
				case "Me failure":
					want, n = 401, 1
				case "method denied", "IAM denied", "current authority denied":
					want = 403
				case "invalid cursor":
					want = 400
				case "storage":
					want = 500
				case "finalization":
					want = 503
				case "quota":
					want = 429
				case "nil metadata":
					want = 500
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
						u.Permissions = map[string]bool{"iam.audit.read": mode != "missing grant"}
						u.MustChangePassword = mode == "restricted"
						return u, nil
					}
					if info.FullMethod != auditv1.AuditService_ListAuditLogs_FullMethodName {
						t.Error(info.FullMethod)
					}
					switch mode {
					case "method denied", "IAM denied", "current authority denied":
						return nil, status.Error(codes.PermissionDenied, "private-sentinel")
					case "invalid cursor":
						return nil, status.Error(codes.InvalidArgument, "private-sentinel")
					case "storage":
						return nil, status.Error(codes.Internal, "private-sentinel")
					case "finalization":
						return nil, status.Error(codes.Unavailable, "private-sentinel")
					case "quota":
						return nil, testutils.ServiceFieldError(t, 429)
					}
					if mode == "success" || mode == "HEAD" || mode == "no origin" {
						return next(c, r)
					}
					out := shared.AuditLogResponse()
					switch mode {
					case "empty":
						out.Items = nil
						out.Meta.Total = 99
						out.Meta.Page = 50
						out.Meta.HasPrev = true
					case "snapshot":
						out.Items[0].SafeBefore = shared.AuditSnapshot()
					case "service only":
						out.Items[0].ActorUserId = nil
					case "user only":
						out.Items[0].ActorService = nil
					case "nil metadata":
						out.Meta = nil
					}
					if f := shared.InvalidAuditCases()[strings.TrimPrefix(mode, "malformed/")]; strings.HasPrefix(mode, "malformed/") && f != nil {
						f(out)
					}
					return out, nil
				})
				defer h.close(t)
				if _, e := h.client.ListAuditLogs(nil, &auditv1.ListAuditLogsRequest{}); e == nil {
					t.Fatal("nilctx")
				}
				if _, e := h.client.ListAuditLogs(context.Background(), nil); e == nil {
					t.Fatal("nilreq")
				}
				md := metadata.Pairs("authorization", "Bearer parent", "x-request-id", "audit-wire", "version", "7", "idempotency-key", "ignored")
				if mode == "conflicting service token" {
					md.Set("x-service-token", "conflicting")
				}
				parent, cancel := context.WithTimeout(metadata.NewOutgoingContext(context.Background(), md), time.Second)
				defer cancel()
				app := shared.NewApp(t, h.client, func(c fiber.Ctx) error { c.SetContext(parent); return c.Next() })
				req := auditWireRequest()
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
						method = auditv1.AuditService_ListAuditLogs_FullMethodName
					}
					if c.method != method || c.tls != tls.VersionTLS13 || c.deadline.IsZero() || c.deadline.After(deadline) {
						t.Fatal(c)
					}
					assertMetadata(t, c.metadata, "x-service-token", cfg.ServiceToken)
					assertMetadata(t, c.metadata, "authorization", userBearer)
					assertMetadata(t, c.metadata, "x-request-id", "audit-wire")
					assertMetadata(t, c.metadata, locale.MetadataKey, "id-ID")
					if i == 1 {
						if len(c.metadata.Get("version")) != 0 || len(c.metadata.Get("idempotency-key")) != 0 {
							t.Fatal(c.metadata)
						}
						actor := uint64(17)
						from := time.Date(2026, 11, 10, 8, 0, 0, 123456789, time.UTC)
						before := from.Add(time.Nanosecond)
						expected := &auditv1.ListAuditLogsRequest{Query: &paginatorv1.PageQuery{Page: 1, Limit: 20, LastId: " %25+/= "}, Filter: &auditv1.AuditLogFilter{ActorUserId: &actor, ActorService: "Service", Action: "UNKNOWN_*", TargetType: "USER", TargetId: "historical-23", OccurredFrom: timestamppb.New(from), OccurredBefore: timestamppb.New(before)}}
						if !proto.Equal(c.request.(*auditv1.ListAuditLogsRequest), expected) {
							t.Fatal(c.request)
						}
					}
					for _, key := range []string{"cookie", "namespace", "user_id"} {
						if len(c.metadata.Get(key)) != 0 {
							t.Fatal(key)
						}
					}
				}
				if want == 200 && (mode == "success" || mode == "no origin") && body != shared.AuditLogBody {
					t.Fatal(body)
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
