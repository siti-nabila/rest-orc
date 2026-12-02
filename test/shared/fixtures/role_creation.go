package fixtures

import (
	"fmt"

	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
)

func RoleCreationRequest() domain.CreateRoleRequest {
	app, code, name, description := " clm ", " clm.reviewer ", " 审核员 ", " \t "
	return domain.CreateRoleRequest{Body: domain.CreateRoleBody{ApplicationCode: &app, Code: &code, Name: &name, Description: &description, PermissionCodes: []string{"clm.contract.update", " clm.contract.read ", "clm.contract.read"}}, IdempotencyKey: " key, 1 "}
}

// CreatedRole models an original command result, not current mutable role state.
func CreatedRole(r *rolev1.CreateRoleRequest) *rolev1.CreateRoleResponse {
	role := RoleSummary()
	role.Code, role.ApplicationCode, role.Name = r.Code, r.ApplicationCode, r.Name
	role.Status, role.Version, role.Description = "ACTIVE", 1, nil
	if r.Description != nil && *r.Description != "" {
		value := *r.Description
		role.Description = &value
	}
	permissions := make([]*permissionv1.PermissionItem, len(r.PermissionCodes))
	for i, code := range r.PermissionCodes {
		permissions[i] = &permissionv1.PermissionItem{Id: uint64(100 + i), ApplicationId: role.ApplicationId, ApplicationCode: role.ApplicationCode, Code: code, Description: fmt.Sprintf("Permission %d", i)}
	}
	return &rolev1.CreateRoleResponse{Role: role, Permissions: permissions}
}

const RoleCreationBody = `{"application_code":" clm ","code":" clm.reviewer ","name":" 审核员 ","description":" \t ","permission_codes":["clm.contract.update"," clm.contract.read ","clm.contract.read"]}`

const RoleCreationJSON = `{"code":"SS","message":"Role created successfully.","data":{"role":{"id":10,"code":"clm.reviewer","name":"审核员","description":null,"application_id":5,"application_code":"clm","status":"ACTIVE","is_system":false,"version":"1","role_code":3,"created_at":"2026-10-20T08:09:10.123456789Z","updated_at":null,"affected_user_count":0},"permissions":[{"id":100,"application_id":5,"application_code":"clm","code":"clm.contract.read","description":"Permission 0"},{"id":101,"application_id":5,"application_code":"clm","code":"clm.contract.update","description":"Permission 1"}]}}`
