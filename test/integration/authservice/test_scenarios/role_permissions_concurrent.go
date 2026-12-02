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

	"github.com/gofiber/fiber/v3"
	applicationv1 "github.com/siti-nabila/api-contracts/pb/application/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	roleerrors "github.com/siti-nabila/api-contracts/pkg/dictionary/role"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror"
	"github.com/siti-nabila/api-contracts/pkg/grpcerror/mapping"
	"github.com/siti-nabila/api-contracts/pkg/locale"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func rolePermissionReplacementMixedMethod(op int) string {
	switch op {
	case 0, 1, 2, 13, 14:
		return rolev1.RoleService_ReplaceRolePermissions_FullMethodName
	case 12:
		return rolev1.RoleService_ChangeRoleStatus_FullMethodName
	case 3:
		return rolev1.RoleService_ListRoles_FullMethodName
	case 4:
		return permissionv1.PermissionService_ListPermissions_FullMethodName
	case 5:
		return applicationv1.ApplicationService_ListApplications_FullMethodName
	case 6:
		return userv1.UserService_GrantUserRoles_FullMethodName
	case 7:
		return userv1.UserService_ListUserApplicationAccess_FullMethodName
	case 8:
		return userv1.UserService_GetUser_FullMethodName
	case 9:
		return userv1.UserService_Login_FullMethodName
	case 10:
		return rolev1.RoleService_CreateRole_FullMethodName
	case 11:
		return rolev1.RoleService_UpdateRole_FullMethodName
	}
	return ""
}

func rolePermissionReplacementWireConcurrent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const count = 45
		entered, release := make(chan struct{}, count), make(chan struct{})
		cfg := secureConfig(t)
		encoder := grpcerror.NewEncoder(mapping.RoleCodeMappings()...)
		h := newTransport(t, cfg, defaultServerTLS(t), func(c context.Context, r any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
			md, _ := metadata.FromIncomingContext(c)
			ids := md.Get("x-request-id")
			if len(ids) != 1 {
				return nil, fmt.Errorf("missing request ID")
			}
			id := ids[0]
			i, _ := strconv.Atoi(id)
			op := i % 15
			if info.FullMethod == userv1.UserService_Me_FullMethodName {
				u := shared.MeUserData()
				u.Id = uint64(100 + i)
				u.Permissions = map[string]bool{"iam.role.update": true, "iam.role.permission.update": i != 15, "iam.role.create": true, "iam.role.read": true, "iam.permission.read": true, "iam.user.read": true, "iam.user.role.grant": true}
				if i == 15 {
					entered <- struct{}{}
					<-release
				}
				return u, nil
			}
			if info.FullMethod != rolePermissionReplacementMixedMethod(op) {
				t.Error("method crossed", id, info.FullMethod)
			}
			if op != 9 {
				if len(md.Get("version")) != 0 {
					t.Error("inherited version")
				}
				if op <= 2 || op == 6 || op == 10 || op >= 12 {
					assertMetadata(t, md, "idempotency-key", "key, "+id)
				} else if len(md.Get("idempotency-key")) != 0 {
					t.Error("read key crossed")
				}
			}
			appCode := "app_" + id
			target := uint64(300 + i)
			switch op {
			case 0, 1, 2, 13, 14:
				q := r.(*rolev1.ReplaceRolePermissionsRequest)
				expected := []string{appCode + ".resource.read"}
				if op == 13 {
					expected = nil
				}
				if q.RoleId != target || q.ExpectedRoleVersion == nil || *q.ExpectedRoleVersion != uint64(9007199254740993+i) || q.Permissions == nil || len(q.Permissions.Codes) != len(expected) || len(expected) > 0 && !reflect.DeepEqual(q.Permissions.Codes, expected) || q.Reason != "调整审核权限 "+id {
					t.Error("replacement payload crossed", id, q)
				}
			case 12:
				q := r.(*rolev1.ChangeRoleStatusRequest)
				if q.RoleId != target || q.ExpectedRoleVersion == nil || *q.ExpectedRoleVersion != uint64(9007199254740993+i) || q.Status == nil || *q.Status != "DISABLED" || q.Reason != "状态审核员 "+id {
					t.Error("status payload crossed", id, q)
				}
			case 11:
				q := r.(*rolev1.UpdateRoleRequest)
				if q.RoleId != target || q.ExpectedRoleVersion == nil || *q.ExpectedRoleVersion != uint64(9007199254740993+i) || q.Name == nil || *q.Name != "审核员 "+id || q.Description != nil || !reflect.DeepEqual(q.FieldMask.Paths, []string{"name"}) {
					t.Error("information payload crossed", id, q)
				}
			case 10:
				q := r.(*rolev1.CreateRoleRequest)
				if q.ApplicationCode != appCode || q.Code != appCode+".reviewer" || q.Name != "创建员 "+id {
					t.Error("creation payload crossed", q)
				}
			case 3:
				if r.(*rolev1.ListRolesRequest).Query.LastId != "role-"+id {
					t.Error("role cursor")
				}
			case 4:
				if r.(*permissionv1.ListPermissionsRequest).ApplicationCode != appCode {
					t.Error("permission scope")
				}
			case 5:
				if r.(*applicationv1.ListApplicationsRequest).Query.LastId != "app-"+id {
					t.Error("application cursor")
				}
			case 6:
				q := r.(*userv1.GrantUserRolesRequest)
				if q.UserId != target || q.ExpectedUserVersion == nil || *q.ExpectedUserVersion != uint64(9007199254740993+i) || !reflect.DeepEqual(q.RoleIds, []uint64{uint64(400 + i)}) {
					t.Error("assignment target/version")
				}
			case 7:
				q := r.(*userv1.ListUserApplicationAccessRequest)
				if q.UserId != target || q.Query.LastId != "access-"+id {
					t.Error("access target")
				}
			case 8:
				if r.(*userv1.GetUserRequest).Id != target {
					t.Error("detail target")
				}
			case 9:
				q := r.(*userv1.AuthRequest)
				if q.Email != "user"+id+"@example.com" || q.Password != "secret-"+id {
					t.Error("login payload")
				}
			}
			entered <- struct{}{}
			<-release
			switch op {
			case 0, 1, 2, 13, 14:
				if op == 2 {
					return nil, encoder.Encode(roleerrors.ErrIdempotencyConflict, locale.English)
				}
				out := shared.ReplacedRolePermissions(r.(*rolev1.ReplaceRolePermissionsRequest))
				out.Role.ApplicationCode = appCode
				out.Role.Code = appCode + ".reviewer"
				out.Role.ApplicationId = uint64(500 + i)
				out.Role.Name = "replacement-" + id
				for _, p := range out.Permissions {
					p.ApplicationCode = appCode
					p.ApplicationId = out.Role.ApplicationId
					p.Description = "permission-" + id
				}
				out.Changed = op == 0 || op == 13
				if op == 14 {
					out.Role.Version = 2
				}
				if i == 30 {
					out.Role.Version = 0
				}
				return out, nil
			case 12:
				return shared.RoleStatusResult(r.(*rolev1.ChangeRoleStatusRequest)), nil
			case 11:
				return shared.UpdatedRole(r.(*rolev1.UpdateRoleRequest)), nil
			case 10:
				out := shared.CreatedRole(r.(*rolev1.CreateRoleRequest))
				out.Role.Id = uint64(200 + i)
				out.Role.ApplicationId = uint64(500 + i)
				return out, nil
			case 3:
				out := shared.RoleList()
				out.Items[0].Name = "role-" + id
				return out, nil
			case 4:
				out := shared.PermissionList()
				out.Items[0].Description = "permission-" + id
				return out, nil
			case 5:
				out := shared.ApplicationList()
				out.Items[0].Name = "application-" + id
				return out, nil
			case 6:
				return &userv1.GrantUserRolesResponse{UserId: target, Version: uint64(9007199254740993 + i), Changed: true, ChangedRoleIds: []uint64{uint64(400 + i)}}, nil
			case 7:
				out := shared.UserAccessHistory(target)
				out.Items[0].Name = "access-" + id
				return out, nil
			case 8:
				out := shared.UserDetailResponse(target)
				out.User.Name = "detail-" + id
				return out, nil
			case 9:
				out := shared.LoginTokenResponse()
				out.Token = "token-" + id
				out.RefreshToken = "refresh-" + id
				return out, nil
			}
			return nil, fmt.Errorf("unexpected method")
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
				op := i % 15
				appCode := "app_" + id
				method, path, body := "GET", "", ""
				switch op {
				case 0, 1, 2, 13, 14:
					method, path = "PUT", fmt.Sprintf("/api/v1/roles/%d/permissions", 300+i)
					permissions := map[string]any{"codes": []string{" " + appCode + ".resource.read ", appCode + ".resource.read"}}
					if op == 13 {
						permissions = map[string]any{}
					}
					raw, _ := json.Marshal(map[string]any{"permissions": permissions, "reason": " \u2003调整审核权限 " + id + " \t "})
					body = string(raw)
				case 12:
					method, path = "PATCH", fmt.Sprintf("/api/v1/roles/%d/status", 300+i)
					raw, _ := json.Marshal(map[string]any{"status": "DISABLED", "reason": " 状态审核员 " + id + " "})
					body = string(raw)
				case 11:
					method, path = "PATCH", fmt.Sprintf("/api/v1/roles/%d", 300+i)
					raw, _ := json.Marshal(map[string]any{"name": " 审核员 " + id + " "})
					body = string(raw)
				case 10:
					method, path = "POST", "/api/v1/roles"
					payload := map[string]any{"application_code": appCode, "code": appCode + ".reviewer", "name": " 创建员 " + id + " "}
					raw, _ := json.Marshal(payload)
					body = string(raw)
				case 3:
					path = "/api/v1/roles?last_id=role-" + id
				case 4:
					path = "/api/v1/permissions?application_code=" + appCode
				case 5:
					path = "/api/v1/applications?last_id=app-" + id
				case 6:
					method = "POST"
					path = fmt.Sprintf("/api/v1/users/%d/roles/grant", 300+i)
					body = fmt.Sprintf(`{"role_ids":["%d"],"reason":" grant %d "}`, 400+i, i)
				case 7:
					path = fmt.Sprintf("/api/v1/users/%d/applications?last_id=access-%s", 300+i, id)
				case 8:
					path = fmt.Sprintf("/api/v1/users/%d", 300+i)
				case 9:
					method, path = "POST", "/api/v1/users/login"
					body = `{"email":"user` + id + `@example.com","password":"secret-` + id + `"}`
				}
				req := httptest.NewRequest(method, path, strings.NewReader(body))
				req.Header.Set("Authorization", "Bearer owner-"+id)
				req.Header.Set("X-Request-ID", id)
				req.Header.Set("Idempotency-Key", "key, "+id)
				if op == 11 {
					req.Header.Del("Idempotency-Key")
				}
				req.Header.Set("Version", strconv.FormatUint(uint64(9007199254740993+i), 10))
				req.Header.Set("Origin", shared.BrowserOrigin)
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set(locale.HTTPHeader, []string{"en", "id", "zh"}[i%3])
				res, err := app.Test(req, fiber.TestConfig{})
				results <- result{i, res, err}
			}(i)
		}
		for range count {
			<-entered
		}
		close(release)
		for range count {
			got := <-results
			i := got.i
			id := strconv.Itoa(i)
			op := i % 15
			body := testutils.ResponseBody(t, got.res, got.err)
			want := 200
			if op == 2 {
				want = 409
			}
			if i == 15 {
				want = 403
			}
			if i == 30 {
				want = 500
			}
			if got.res.StatusCode != want || got.res.Header.Get("Cache-Control") != "no-store" || op != 9 && len(got.res.Cookies()) != 0 {
				t.Fatal(i, want, got.res.StatusCode, body)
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
			case 0, 1, 13, 14:
				var role map[string]json.RawMessage
				var permissions []struct{ Code, Description string }
				if json.Unmarshal(env.Data["role"], &role) != nil || json.Unmarshal(env.Data["permissions"], &permissions) != nil {
					t.Fatal(body)
				}
				changed := "false"
				if op == 0 || op == 13 {
					changed = "true"
				}
				version := strconv.FormatUint(uint64(9007199254740993+i), 10)
				if op == 14 {
					version = "2"
				}
				if len(env.Data) != 3 || len(role) != 13 || string(role["id"]) != strconv.Itoa(300+i) || string(role["name"]) != `"replacement-`+id+`"` || string(role["version"]) != `"`+version+`"` || string(env.Data["changed"]) != changed || strings.Contains(body, "调整审核权限") {
					t.Fatal("replacement result crossed", i, body)
				}
				if op == 13 {
					if string(env.Data["permissions"]) != "[]" {
						t.Fatal(body)
					}
				} else if len(permissions) != 1 || permissions[0].Code != "app_"+id+".resource.read" || permissions[0].Description != "permission-"+id {
					t.Fatal(body)
				}
			case 12:
				if len(env.Data) != 4 || string(env.Data["role_id"]) != strconv.Itoa(300+i) || string(env.Data["status"]) != `"DISABLED"` || string(env.Data["changed"]) != "false" {
					t.Fatal(body)
				}
			case 11:
				if !strings.Contains(body, `"name":"审核员 `+id+`"`) || !strings.Contains(body, `"id":`+strconv.Itoa(300+i)) {
					t.Fatal("information result crossed", body)
				}
			case 10:
				if !strings.Contains(body, `"name":"创建员 `+id+`"`) || !strings.Contains(body, `"version":"1"`) || strings.Contains(body, `"changed"`) {
					t.Fatal("creation result crossed", body)
				}
			case 3:
				if !strings.Contains(body, `"name":"role-`+id+`"`) {
					t.Fatal(body)
				}
			case 4:
				if !strings.Contains(body, `"description":"permission-`+id+`"`) {
					t.Fatal(body)
				}
			case 5:
				if !strings.Contains(body, `"name":"application-`+id+`"`) {
					t.Fatal(body)
				}
			case 6:
				if string(env.Data["user_id"]) != strconv.Itoa(300+i) || string(env.Data["version"]) != `"`+strconv.FormatUint(uint64(9007199254740993+i), 10)+`"` {
					t.Fatal(body)
				}
			case 7:
				if !strings.Contains(body, `"name":"access-`+id+`"`) {
					t.Fatal(body)
				}
			case 8:
				if !strings.Contains(body, `"name":"detail-`+id+`"`) {
					t.Fatal(body)
				}
			case 9:
				if len(got.res.Cookies()) != 2 || !strings.Contains(body, "token-"+id) {
					t.Fatal(body)
				}
			}
		}
		calls, dials := h.snapshot()
		if dials != 1 {
			t.Fatal(dials)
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
			if i%15 != 9 {
				assertMetadata(t, c.metadata, "authorization", "Bearer owner-"+id)
			}
		}
		for i := 0; i < count; i++ {
			want := []string{userv1.UserService_Me_FullMethodName, rolePermissionReplacementMixedMethod(i % 15)}
			if i == 15 {
				want = want[:1]
			}
			if i%15 == 9 {
				want = want[1:]
			}
			if !reflect.DeepEqual(byID[strconv.Itoa(i)], want) {
				t.Fatal("order/retry", i, byID[strconv.Itoa(i)], want)
			}
		}
	})
}
