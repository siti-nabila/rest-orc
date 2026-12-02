package test_scenarios

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"testing/synctest"

	applicationv1 "github.com/siti-nabila/api-contracts/pb/application/v1"
	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
)

func iamFirst(t *testing.T, data map[string]json.RawMessage) map[string]json.RawMessage {
	t.Helper()
	var items []map[string]json.RawMessage
	if json.Unmarshal(data["items"], &items) != nil || len(items) == 0 {
		t.Fatal("missing selectable item")
	}
	return items[0]
}
func iamVersion(t *testing.T, data map[string]json.RawMessage) (string, uint64) {
	t.Helper()
	text := iamString(t, data, "version")
	value, e := strconv.ParseUint(text, 10, 64)
	if e != nil || value == 0 {
		t.Fatal("invalid returned version")
	}
	return text, value
}
func iamPolicyJourney(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newIAMJourney(t)
		operator := "Bearer operator"
		self := "Bearer policy-user"
		page := func(field string, desc bool) *paginatorv1.PageQuery {
			return &paginatorv1.PageQuery{Page: 1, Limit: 20, Sort: []*paginatorv1.Sort{{Field: field, Desc: desc}}}
		}
		applications := shared.ApplicationList()
		applications.Items[0].Status = "ACTIVE"
		j.expect(iamMe(operator, 99, false, "iam.permission.read"), iamStep{method: applicationv1.ApplicationService_ListApplications_FullMethodName, bearer: operator, input: &applicationv1.ListApplicationsRequest{Query: page("id", true), Filter: &applicationv1.ApplicationFilter{}}, output: applications})
		_, data := j.send("GET", "/api/v1/applications/options", "", operator, "", "", nil, "", 200)
		app := iamString(t, iamFirst(t, data), "value")
		permissions := shared.PermissionList()
		j.expect(iamMe(operator, 99, false, "iam.permission.read"), iamStep{method: permissionv1.PermissionService_ListPermissions_FullMethodName, bearer: operator, input: &permissionv1.ListPermissionsRequest{Query: page("id", true), ApplicationCode: app}, output: permissions})
		_, data = j.send("GET", "/api/v1/permissions/options?application_code="+app, "", operator, "", "", nil, "", 200)
		permission := iamString(t, iamFirst(t, data), "value")
		roleQuery := page("created_at", true)
		roleQuery.Sort = append(roleQuery.Sort, &paginatorv1.Sort{Field: "updated_at", Desc: true}, &paginatorv1.Sort{Field: "id", Desc: true})
		j.expect(iamMe(operator, 99, false, "iam.role.read"), iamStep{method: rolev1.RoleService_ListRoles_FullMethodName, bearer: operator, input: &rolev1.ListRolesRequest{Query: roleQuery, Filter: &rolev1.RoleFilter{ApplicationCode: app}}, output: shared.RoleList()})
		j.send("GET", "/api/v1/roles/options?application_code="+app, "", operator, "", "", nil, "", 200)
		create := &rolev1.CreateRoleRequest{ApplicationCode: app, Code: app + ".reviewer", Name: "Reviewer", PermissionCodes: []string{permission}}
		j.expect(iamMe(operator, 99, false, "iam.role.create"), iamStep{method: rolev1.RoleService_CreateRole_FullMethodName, bearer: operator, key: "new-role", input: create, output: shared.CreatedRole(create)})
		_, data = j.send("POST", "/api/v1/roles", fmt.Sprintf(`{"application_code":%q,"code":%q,"name":"Reviewer","permission_codes":[%q]}`, app, create.Code, permission), operator, "", "new-role", nil, "", 200)
		role := iamObject(t, data, "role")
		roleID := iamID(t, role, "id")
		roleVersion, rv := iamVersion(t, role)
		replace := &rolev1.ReplaceRolePermissionsRequest{RoleId: roleID, ExpectedRoleVersion: &rv, Permissions: &rolev1.PermissionSet{Codes: []string{permission}}, Reason: "Approved mapping"}
		replaced := shared.ReplacedRolePermissions(replace)
		replaced.Role.Version = rv + 1
		replaced.Changed = true
		j.expect(iamMe(operator, 99, false, "iam.role.permission.update"), iamStep{method: rolev1.RoleService_ReplaceRolePermissions_FullMethodName, bearer: operator, key: "role-map", input: replace, output: replaced})
		_, data = j.send("PUT", fmt.Sprintf("/api/v1/roles/%d/permissions", roleID), fmt.Sprintf(`{"permissions":{"codes":[%q]},"reason":"Approved mapping"}`, permission), operator, roleVersion, "role-map", nil, "", 200)
		roleVersion, rv = iamVersion(t, iamObject(t, data, "role"))
		j.expect(iamMe(operator, 99, false, "iam.user.read"), iamStep{method: userv1.UserService_GetUser_FullMethodName, bearer: operator, input: &userv1.GetUserRequest{Id: 17}, output: shared.UserDetailResponse(17)})
		_, data = j.send("GET", "/api/v1/users/17", "", operator, "", "", nil, "", 200)
		userID := iamID(t, data, "id")
		userVersion, uv := iamVersion(t, data)
		grant := &applicationv1.GrantApplicationAccessRequest{UserId: userID, ApplicationCode: app, RoleIds: []uint64{roleID}, Reason: "Approved access", ExpectedUserVersion: &uv}
		j.expect(iamMe(operator, 99, false, "iam.user.application.grant", "iam.user.role.grant"), iamStep{method: applicationv1.ApplicationService_GrantApplicationAccess_FullMethodName, bearer: operator, key: "grant-access", input: grant, output: &applicationv1.GrantApplicationAccessResponse{UserId: userID, ApplicationId: 5, AccessStatus: ptr("ACTIVE"), Version: uv + 1, Changed: true}})
		_, data = j.send("POST", fmt.Sprintf("/api/v1/users/%d/applications/%s/grant", userID, app), fmt.Sprintf(`{"role_ids":[%q],"reason":"Approved access"}`, strconv.FormatUint(roleID, 10)), operator, userVersion, "grant-access", nil, "", 200)
		userVersion, uv = iamVersion(t, data)
		roles := shared.UserRoleList(userID)
		roles.Version = uv
		roles.Items[0].RoleId = roleID
		roles.Items[0].Code = create.Code
		roles.Items[0].Status = "ACTIVE"
		roles.Items[0].RoleStatus = "ACTIVE"
		roles.Items[0].ApplicationStatus = "ACTIVE"
		j.expect(iamMe(operator, 99, false, "iam.user.read"), iamStep{method: userv1.UserService_ListUserRoles_FullMethodName, bearer: operator, input: &userv1.ListUserRolesRequest{UserId: userID, Query: page("id", false), Filter: &userv1.UserRoleAssignmentFilter{ApplicationCode: app}}, output: roles})
		j.send("GET", fmt.Sprintf("/api/v1/users/%d/roles?application_code=%s", userID, app), "", operator, "", "", nil, "", 200)
		access := shared.UserAccessHistory(userID)
		access.Version = uv
		access.Items[0].ApplicationStatus = "ACTIVE"
		access.Items[0].Status = "ACTIVE"
		j.expect(iamMe(operator, 99, false, "iam.user.read"), iamStep{method: userv1.UserService_ListUserApplicationAccess_FullMethodName, bearer: operator, input: &userv1.ListUserApplicationAccessRequest{UserId: userID, Query: page("application_id", false), Filter: &userv1.UserApplicationAccessFilter{ApplicationCode: app}}, output: access})
		j.send("GET", fmt.Sprintf("/api/v1/users/%d/applications?application_code=%s", userID, app), "", operator, "", "", nil, "", 200)
		effective := &userv1.GetEffectivePermissionsResponse{UserId: userID, UserStatus: "ACTIVE", Version: uv, Permissions: []*userv1.EffectivePermission{{Code: permission, Roles: []*userv1.EffectivePermissionRole{{RoleId: roleID, Code: create.Code}}}}}
		j.expect(iamMe(self, int32(userID), false), iamStep{method: userv1.UserService_GetMyEffectivePermissions_FullMethodName, bearer: self, input: &userv1.GetMyEffectivePermissionsRequest{ApplicationCode: app}, output: effective})
		j.send("GET", "/api/v1/me/effective-permissions?application_code="+app, "", self, "", "", nil, "", 200)
		j.expect(iamMe(operator, 99, false, "iam.user.read"), iamStep{method: userv1.UserService_GetUserEffectivePermissions_FullMethodName, bearer: operator, input: &userv1.GetUserEffectivePermissionsRequest{UserId: userID, ApplicationCode: app}, output: effective})
		j.send("GET", fmt.Sprintf("/api/v1/users/%d/effective-permissions?application_code=%s", userID, app), "", operator, "", "", nil, "", 200)
		evaluation := &authorizationv1.EvaluateAccessRequest{ApplicationCode: app, PermissionCode: permission}
		allowed := shared.AccessDecisionResponse(userID)
		allowed.UserVersion = uv
		allowed.Allowed = true
		allowed.Reason = 1
		j.expect(iamMe(self, int32(userID), false), iamStep{method: authorizationv1.AuthorizationService_EvaluateAccess_FullMethodName, bearer: self, input: evaluation, output: allowed})
		_, data = j.send("GET", "/api/v1/me/access-evaluation?application_code="+app+"&permission_code="+permission, "", self, "", "", nil, "", 200)
		if string(data["allowed"]) != "true" {
			t.Fatal("allowed decision lost")
		}
		disable := &rolev1.ChangeRoleStatusRequest{RoleId: roleID, Status: ptr("DISABLED"), Reason: "Disable policy", ExpectedRoleVersion: &rv}
		disabled := shared.RoleStatusResult(disable)
		disabled.Version = rv + 1
		disabled.Changed = true
		j.expect(iamMe(operator, 99, false, "iam.role.update"), iamStep{method: rolev1.RoleService_ChangeRoleStatus_FullMethodName, bearer: operator, key: "disable-policy", input: disable, output: disabled})
		j.send("PATCH", fmt.Sprintf("/api/v1/roles/%d/status", roleID), `{"status":"DISABLED","reason":"Disable policy"}`, operator, roleVersion, "disable-policy", nil, "", 200)
		denied := shared.AccessDecisionResponse(userID)
		denied.UserVersion = uv
		j.expect(iamMe(self, int32(userID), false), iamStep{method: authorizationv1.AuthorizationService_EvaluateAccess_FullMethodName, bearer: self, input: evaluation, output: denied})
		_, data = j.send("GET", "/api/v1/me/access-evaluation?application_code="+app+"&permission_code="+permission, "", self, "", "", nil, "", 200)
		if string(data["allowed"]) != "false" || iamString(t, data, "user_version") != userVersion {
			t.Fatal("same user version policy denial lost")
		}
		j.expect(iamMe(operator, 99, false, "iam.user.application.revoke", "iam.user.role.revoke"), iamStep{method: applicationv1.ApplicationService_RevokeApplicationAccess_FullMethodName, bearer: operator, key: "revoke-access", input: &applicationv1.RevokeApplicationAccessRequest{UserId: userID, ApplicationCode: app, Reason: "Remove access", ExpectedUserVersion: &uv}, output: &applicationv1.RevokeApplicationAccessResponse{UserId: userID, ApplicationId: 5, AccessStatus: ptr("REVOKED"), Version: uv + 1, Changed: true}})
		j.send("POST", fmt.Sprintf("/api/v1/users/%d/applications/%s/revoke", userID, app), `{"reason":"Remove access"}`, operator, userVersion, "revoke-access", nil, "", 200)
		audit := shared.AuditLogResponse()
		audit.Items[0].ActorUserId = ptr(uint64(99))
		audit.Items[0].TargetId = strconv.FormatUint(userID, 10)
		audit.Items[0].Action = "APPLICATION_ACCESS_REVOKED"
		audit.Items[0].RequestId = ptr("iam-journey")
		j.expect(iamMe(operator, 99, false, "iam.audit.read"), iamStep{method: auditv1.AuditService_ListAuditLogs_FullMethodName, bearer: operator, input: &auditv1.ListAuditLogsRequest{Query: &paginatorv1.PageQuery{Page: 1, Limit: 20}, Filter: &auditv1.AuditLogFilter{ActorUserId: ptr(uint64(99)), Action: "APPLICATION_ACCESS_REVOKED", TargetType: "USER", TargetId: strconv.FormatUint(userID, 10)}}, output: audit})
		_, data = j.send("GET", fmt.Sprintf("/api/v1/audit-logs?actor_user_id=99&action=APPLICATION_ACCESS_REVOKED&target_type=USER&target_id=%d", userID), "", operator, "", "", nil, "", 200)
		item := iamFirst(t, data)
		if iamString(t, item, "id") != "9007199254740993" || string(item["safe_before"]) != "null" || string(item["safe_after"]) != "{}" || iamString(t, item, "request_id") != "iam-journey" {
			t.Fatal("safe correlated audit lost")
		}
	})
}
