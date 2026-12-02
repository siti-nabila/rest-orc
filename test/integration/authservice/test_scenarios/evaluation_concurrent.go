package test_scenarios

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gofiber/fiber/v3"
	applicationv1 "github.com/siti-nabila/api-contracts/pb/application/v1"
	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func evaluationMixedMethod(op int) string {
	switch op {
	case 21, 22, 23, 24, 25, 26, 27:
		return authorizationv1.AuthorizationService_EvaluateAccess_FullMethodName
	case 15, 16, 17, 18, 19, 20:
		return auditv1.AuditService_ListAuditLogs_FullMethodName
	case 0, 1, 5:
		return userv1.UserService_GetMyEffectivePermissions_FullMethodName
	case 2, 3, 4, 14:
		return userv1.UserService_GetUserEffectivePermissions_FullMethodName
	case 6:
		return rolev1.RoleService_ReplaceRolePermissions_FullMethodName
	case 7:
		return rolev1.RoleService_ChangeRoleStatus_FullMethodName
	case 8:
		return userv1.UserService_GrantUserRoles_FullMethodName
	case 9:
		return userv1.UserService_ListUserApplicationAccess_FullMethodName
	case 10:
		return rolev1.RoleService_ListRoles_FullMethodName
	case 11:
		return permissionv1.PermissionService_ListPermissions_FullMethodName
	case 12:
		return applicationv1.ApplicationService_ListApplications_FullMethodName
	case 13:
		return userv1.UserService_Login_FullMethodName
	}
	return ""
}

func evaluationWireConcurrent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const count = 84
		entered, release := make(chan struct{}, count), make(chan struct{})
		cfg := secureConfig(t)
		h := newTransport(t, cfg, defaultServerTLS(t), func(c context.Context, r any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
			md, _ := metadata.FromIncomingContext(c)
			ids := md.Get("x-request-id")
			if len(ids) != 1 {
				return nil, fmt.Errorf("missing request ID")
			}
			id := ids[0]
			i, _ := strconv.Atoi(id)
			op := i % 28
			appCode := "app_" + id
			target := uint64(300 + i)
			if info.FullMethod == userv1.UserService_Me_FullMethodName {
				u := shared.MeUserData()
				u.Id = uint64(100 + i)
				u.Version = 1
				u.Permissions = map[string]bool{"iam.audit.read": op != 20, "iam.user.read": op != 4, "iam.role.permission.update": true, "iam.role.update": true, "iam.user.role.grant": true, "iam.role.read": true, "iam.permission.read": true}
				if op == 27 {
					u.MustChangePassword = true
				}
				if op >= 21 {
					u.Permissions[appCode+".doc.read"] = op != 21
				}
				if op == 4 || op == 20 || op == 27 {
					entered <- struct{}{}
					<-release
				}
				return u, nil
			}
			if info.FullMethod != evaluationMixedMethod(op) {
				t.Error("method crossed", id, info.FullMethod)
			}
			if op != 13 {
				if len(md.Get("version")) != 0 {
					t.Error("inherited version")
				}
				if op >= 6 && op <= 8 {
					assertMetadata(t, md, "idempotency-key", "key, "+id)
				} else if len(md.Get("idempotency-key")) != 0 {
					t.Error("inherited read key")
				}
			}
			switch q := r.(type) {
			case *authorizationv1.EvaluateAccessRequest:
				if q.ApplicationCode != appCode || q.PermissionCode != appCode+".doc.read" {
					t.Error("evaluation selectors crossed", q)
				}
			case *auditv1.ListAuditLogsRequest:
				if q.Query.LastId != "audit-"+id || q.Query.Page != 1 || q.Query.Limit != 20 || len(q.Query.Fields) > 0 || len(q.Query.Sort) > 0 || q.Query.Search != nil || q.Filter.Action != "action-"+id || q.Filter.TargetType != "Historical" || q.Filter.TargetId != "deleted-"+id || q.Filter.OccurredFrom.Nanos != int32(i+1) || q.Filter.OccurredBefore.Nanos != int32(i+2) {
					t.Error("audit selection crossed", q)
				}
				if i%2 == 0 {
					if q.Filter.ActorUserId == nil || *q.Filter.ActorUserId != uint64(400+i) {
						t.Error(q)
					}
				} else if q.Filter.ActorUserId != nil {
					t.Error(q)
				}

			case *userv1.GetMyEffectivePermissionsRequest:
				want := ""
				if op == 1 || op == 5 {
					want = appCode
				}
				if q.ApplicationCode != want {
					t.Error("self filter crossed", q)
				}
			case *userv1.GetUserEffectivePermissionsRequest:
				want := ""
				if op == 3 || op == 14 {
					want = appCode
				}
				if q.UserId != target || q.ApplicationCode != want {
					t.Error("target/filter crossed", q)
				}
			case *rolev1.ReplaceRolePermissionsRequest:
				if q.RoleId != target || q.ExpectedRoleVersion == nil || *q.ExpectedRoleVersion != uint64(9007199254740993+i) || q.Permissions == nil || !reflect.DeepEqual(q.Permissions.Codes, []string{"clm.contract.read"}) || q.Reason != "change "+id {
					t.Error("replacement crossed", q)
				}
			case *rolev1.ChangeRoleStatusRequest:
				if q.RoleId != target || q.Status == nil || *q.Status != "DISABLED" || q.Reason != "status "+id || q.ExpectedRoleVersion == nil || *q.ExpectedRoleVersion != uint64(9007199254740993+i) {
					t.Error("status crossed", q)
				}
			case *userv1.GrantUserRolesRequest:
				if q.UserId != target || !reflect.DeepEqual(q.RoleIds, []uint64{uint64(400 + i)}) || q.Reason != "grant "+id || q.ExpectedUserVersion == nil || *q.ExpectedUserVersion != uint64(9007199254740993+i) {
					t.Error("assignment crossed", q)
				}
			case *userv1.ListUserApplicationAccessRequest:
				if q.UserId != target || q.Query.LastId != "access-"+id {
					t.Error("access crossed", q)
				}
			case *rolev1.ListRolesRequest:
				if q.Query.LastId != "role-"+id {
					t.Error("role query crossed", q)
				}
			case *permissionv1.ListPermissionsRequest:
				if q.ApplicationCode != appCode {
					t.Error("permission filter crossed", q)
				}
			case *applicationv1.ListApplicationsRequest:
				if q.Query.LastId != "application-"+id {
					t.Error("application cursor crossed", q)
				}
			case *userv1.AuthRequest:
				if q.Email != "user"+id+"@example.com" || q.Password != "secret-"+id {
					t.Error("public credentials crossed")
				}
			}
			entered <- struct{}{}
			<-release
			switch op {
			case 21, 22, 23, 24, 25, 26:
				if op == 25 {
					return nil, status.Error(codes.Unavailable, "private-sentinel")
				}
				out := shared.AccessDecisionResponse(uint64(100 + i))
				out.UserVersion = uint64(9007199254740993 + i)
				out.Sid = fmt.Sprintf("abcdefab-abcd-abcd-abcd-%012x", i)
				out.EvaluatedAt.Nanos = int32(i + 1)
				out.Reason = authorizationv1.AccessDecisionReason(op - 20)
				out.Allowed = op == 21
				if op == 26 {
					out.Reason = 99
				}
				return out, nil
			case 15, 16, 17, 18, 19:
				if op == 18 {
					return nil, status.Error(codes.InvalidArgument, "private-sentinel")
				}
				out := shared.AuditLogResponse()
				out.Items[0].Id = uint64(9007199254740993 + i)
				actor := uint64(400 + i)
				out.Items[0].ActorUserId = &actor
				service := "service-" + id
				out.Items[0].ActorService = &service
				out.Items[0].SafeBefore = nil
				out.Items[0].SafeAfter = nil
				if op == 16 {
					out.Items[0].SafeBefore = &auditv1.AuditSnapshot{}
					out.Items[0].SafeAfter = &auditv1.AuditSnapshot{}
				}
				if op == 17 {
					out.Items[0].SafeBefore = shared.AuditSnapshot()
					out.Items[0].SafeAfter = shared.AuditSnapshot()
					out.Items[0].SafeAfter.Name = &id
				}
				if op == 19 {
					out.Items[0].Id = 0
				}
				return out, nil
			case 0, 1, 2, 3, 5, 14:
				if op == 5 {
					return nil, status.Error(codes.Unavailable, "private-sentinel")
				}
				if op <= 1 {
					target = uint64(100 + i)
				}
				out := shared.EffectivePermissionsResponse(target)
				out.Version = uint64(9007199254740993 + i)
				out.Permissions[0].Code = appCode + ".invoice.read"
				out.Permissions[1].Code = appCode + ".invoice.write"
				out.Permissions[0].Roles[0].Code = "source-" + id
				out.Permissions[0].Roles[1].Code = "overlap-" + id
				if op == 2 {
					out.UserStatus = "SUSPENDED"
				}
				if op == 3 {
					out.UserStatus = "DEACTIVATED"
					out.Permissions = out.Permissions[:1]
				}
				if op == 14 {
					out.Version = 0
				}
				return out, nil
			case 6:
				return shared.ReplacedRolePermissions(r.(*rolev1.ReplaceRolePermissionsRequest)), nil
			case 7:
				return shared.RoleStatusResult(r.(*rolev1.ChangeRoleStatusRequest)), nil
			case 8:
				return &userv1.GrantUserRolesResponse{UserId: target, Version: uint64(9007199254740993 + i), Changed: true, ChangedRoleIds: []uint64{uint64(400 + i)}}, nil
			case 9:
				out := shared.UserAccessHistory(target)
				out.Items[0].Name = "access-" + id
				return out, nil
			case 10:
				out := shared.RoleList()
				out.Items[0].Name = "role-" + id
				return out, nil
			case 11:
				out := shared.PermissionList()
				out.Items[0].Description = "permission-" + id
				return out, nil
			case 12:
				out := shared.ApplicationList()
				out.Items[0].Name = "application-" + id
				return out, nil
			case 13:
				out := shared.LoginTokenResponse()
				out.Token = "token-" + id
				out.RefreshToken = "refresh-" + id
				return out, nil
			}
			return nil, fmt.Errorf("unexpected operation")
		})
		defer h.close(t)
		app := shared.NewApp(t, h.client, func(c fiber.Ctx) error {
			md := metadata.Pairs("x-request-id", c.Get("X-Request-ID"), "version", "inherited", "idempotency-key", "inherited")
			c.SetContext(metadata.NewOutgoingContext(c.Context(), md))
			return c.Next()
		})
		type result struct {
			i   int
			res *http.Response
			err error
		}
		results := make(chan result, count)
		for i := 0; i < count; i++ {
			go func(i int) {
				id := strconv.Itoa(i)
				op := i % 28
				appCode := "app_" + id
				target := 300 + i
				method, path, body := "GET", "", ""
				switch op {
				case 21, 22, 23, 24, 25, 26, 27:
					path = "/api/v1/me/access-evaluation?application_code=%20" + appCode + "%20&permission_code=" + appCode + ".doc.read&user_id=99&sid=forged"
					body = "{"
				case 15, 16, 17, 18, 19, 20:
					path = "/api/v1/audit-logs?last_id=audit-" + id + "&action=action-" + id + "&target_type=Historical&target_id=deleted-" + id + "&occurred_from=" + time.Date(2026, 11, 10, 0, 0, 0, i+1, time.UTC).Format(time.RFC3339Nano) + "&occurred_before=" + time.Date(2026, 11, 10, 0, 0, 0, i+2, time.UTC).Format(time.RFC3339Nano)
					if i%2 == 0 {
						path += "&actor_user_id=" + strconv.Itoa(400+i)
					}
				case 0:
					path = "/api/v1/me/effective-permissions"
				case 1, 5:
					path = "/api/v1/me/effective-permissions?application_code=%20" + appCode + "%20"
				case 2, 4:
					path = fmt.Sprintf("/api/v1/users/%d/effective-permissions", target)
				case 3, 14:
					path = fmt.Sprintf("/api/v1/users/%d/effective-permissions?application_code=%s", target, appCode)
				case 6:
					method = "PUT"
					path = fmt.Sprintf("/api/v1/roles/%d/permissions", target)
					body = `{"permissions":{"codes":[" clm.contract.read ","clm.contract.read"]},"reason":" change ` + id + ` "}`
				case 7:
					method = "PATCH"
					path = fmt.Sprintf("/api/v1/roles/%d/status", target)
					body = `{"status":"DISABLED","reason":" status ` + id + ` "}`
				case 8:
					method = "POST"
					path = fmt.Sprintf("/api/v1/users/%d/roles/grant", target)
					body = fmt.Sprintf(`{"role_ids":["%d"],"reason":" grant %d "}`, 400+i, i)
				case 9:
					path = fmt.Sprintf("/api/v1/users/%d/applications?last_id=access-%s", target, id)
				case 10:
					path = "/api/v1/roles?last_id=role-" + id
				case 11:
					path = "/api/v1/permissions?application_code=" + appCode
				case 12:
					path = "/api/v1/applications?last_id=application-" + id
				case 13:
					method, path = "POST", "/api/v1/users/login"
					body = `{"email":"user` + id + `@example.com","password":"secret-` + id + `"}`
				}
				req := httptest.NewRequest(method, path, strings.NewReader(body))
				req.Header.Set("Authorization", "Bearer owner-"+id)
				req.Header.Set("X-Request-ID", id)
				req.Header.Set("Origin", shared.BrowserOrigin)
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set(locale.HTTPHeader, []string{"en", "id", "zh"}[i%3])
				req.Header.Set("Idempotency-Key", "key, "+id)
				req.Header.Set("Version", strconv.FormatUint(uint64(9007199254740993+i), 10))
				res, err := app.Test(req, fiber.TestConfig{})
				results <- result{i, res, err}
			}(i)
		}
		for i := 0; i < count; i++ {
			<-entered
		}
		close(release)
		for i := 0; i < count; i++ {
			got := <-results
			id := strconv.Itoa(got.i)
			op := got.i % 28
			body := testutils.ResponseBody(t, got.res, got.err)
			want := 200
			if op == 4 || op == 20 || op == 27 {
				want = 403
			}
			if op == 5 || op == 25 {
				want = 503
			}
			if op == 14 || op == 19 || op == 26 {
				want = 500
			}
			if op == 18 {
				want = 400
			}
			if got.res.StatusCode != want || got.res.Header.Get("Cache-Control") != "no-store" || op != 13 && len(got.res.Cookies()) != 0 || strings.Contains(body, "private-sentinel") {
				t.Fatal(got.i, got.res.StatusCode, want, body)
			}
			if want != 200 {
				if !strings.Contains(body, `"data":[]`) {
					t.Fatal(body)
				}
				continue
			}
			var env struct{ Data map[string]json.RawMessage }
			if json.Unmarshal([]byte(body), &env) != nil {
				t.Fatal(body)
			}
			switch op {
			case 21, 22, 23, 24:
				reason := []string{"ALLOWED", "PERMISSION_MISSING", "APPLICATION_INACTIVE", "APPLICATION_ACCESS_REQUIRED"}[op-21]
				wantAt := shared.AccessDecisionResponse(17).EvaluatedAt.AsTime().Add(time.Duration(got.i + 1 - 123456789)).Format(time.RFC3339Nano)
				if len(env.Data) != 6 || string(env.Data["allowed"]) != strconv.FormatBool(op == 21) || string(env.Data["reason"]) != `"`+reason+`"` || string(env.Data["user_id"]) != strconv.Itoa(100+got.i) || string(env.Data["sid"]) != fmt.Sprintf(`"abcdefab-abcd-abcd-abcd-%012x"`, got.i) || string(env.Data["user_version"]) != `"`+strconv.FormatUint(uint64(9007199254740993+got.i), 10)+`"` || string(env.Data["evaluated_at"]) != `"`+wantAt+`"` {
					t.Fatal("evaluation response crossed", got.i, body)
				}
			case 15, 16, 17:
				if !strings.Contains(body, `"id":"`+strconv.FormatUint(uint64(9007199254740993+got.i), 10)+`"`) || !strings.Contains(body, `"actor_user_id":`+strconv.Itoa(400+got.i)) || !strings.Contains(body, `"actor_service":"service-`+id+`"`) {
					t.Fatal("audit result crossed", body)
				}
				if op == 15 && !strings.Contains(body, `"safe_before":null,"safe_after":null`) {
					t.Fatal(body)
				}
				if op == 16 && !strings.Contains(body, `"safe_before":{},"safe_after":{}`) {
					t.Fatal(body)
				}
				if op == 17 && !strings.Contains(body, `"name":"`+id+`"`) {
					t.Fatal(body)
				}
			case 0, 1, 2, 3:
				target := 300 + got.i
				if op <= 1 {
					target = 100 + got.i
				}
				status := "ACTIVE"
				if op == 2 {
					status = "SUSPENDED"
				}
				if op == 3 {
					status = "DEACTIVATED"
				}
				if len(env.Data) != 4 || string(env.Data["user_id"]) != strconv.Itoa(target) || string(env.Data["user_status"]) != `"`+status+`"` || string(env.Data["version"]) != `"`+strconv.FormatUint(uint64(9007199254740993+got.i), 10)+`"` || !strings.Contains(body, `"code":"app_`+id+`.invoice.read"`) || !strings.Contains(body, `"code":"source-`+id+`"`) || !strings.Contains(body, `"code":"overlap-`+id+`"`) {
					t.Fatal("effective result crossed", got.i, body)
				}
			case 6:
				if !strings.Contains(body, `"id":`+strconv.Itoa(300+got.i)) || string(env.Data["changed"]) != "false" {
					t.Fatal(body)
				}
			case 7:
				if string(env.Data["role_id"]) != strconv.Itoa(300+got.i) || string(env.Data["status"]) != `"DISABLED"` {
					t.Fatal(body)
				}
			case 8:
				if string(env.Data["user_id"]) != strconv.Itoa(300+got.i) || string(env.Data["changed_role_ids"]) != "["+strconv.Itoa(400+got.i)+"]" {
					t.Fatal(body)
				}
			case 9:
				if !strings.Contains(body, `"name":"access-`+id+`"`) {
					t.Fatal(body)
				}
			case 10:
				if !strings.Contains(body, `"name":"role-`+id+`"`) {
					t.Fatal(body)
				}
			case 11:
				if !strings.Contains(body, `"description":"permission-`+id+`"`) {
					t.Fatal(body)
				}
			case 12:
				if !strings.Contains(body, `"name":"application-`+id+`"`) {
					t.Fatal(body)
				}
			case 13:
				if len(got.res.Cookies()) != 2 || !strings.Contains(body, "token-"+id) {
					t.Fatal(body)
				}
			}
		}
		calls, dials := h.snapshot()
		if dials != 1 {
			t.Fatal("dials", dials)
		}
		byID := map[string][]string{}
		for _, c := range calls {
			id := c.metadata.Get("x-request-id")[0]
			i, _ := strconv.Atoi(id)
			byID[id] = append(byID[id], c.method)
			if c.tls != tls.VersionTLS13 || c.deadline.IsZero() {
				t.Fatal("TLS/deadline")
			}
			assertMetadata(t, c.metadata, "x-service-token", cfg.ServiceToken)
			assertMetadata(t, c.metadata, locale.MetadataKey, []string{"en", "id", "zh"}[i%3])
			if i%28 != 13 {
				assertMetadata(t, c.metadata, "authorization", "Bearer owner-"+id)
			}
		}
		for i := 0; i < count; i++ {
			want := []string{userv1.UserService_Me_FullMethodName, evaluationMixedMethod(i % 28)}
			if i%28 == 4 || i%28 == 20 || i%28 == 27 {
				want = want[:1]
			}
			if i%28 == 13 {
				want = want[1:]
			}
			if !reflect.DeepEqual(byID[strconv.Itoa(i)], want) {
				t.Fatal("order/count crossed", i, byID[strconv.Itoa(i)], want)
			}
		}
	})
}
