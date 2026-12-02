package fixtures

import (
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
)

const RoleUpdateBody = `{"name":" 审核员 ","description":" \t "}`

const RoleUpdateJSON = `{"code":"SS","message":"Role updated successfully.","data":{"role":{"id":10,"code":"clm.legal_reviewer","name":"审核员","description":null,"application_id":5,"application_code":"clm","status":"DISABLED","is_system":false,"version":"9007199254740993","role_code":3,"created_at":"2026-10-20T08:09:10.123456789Z","updated_at":null,"affected_user_count":0},"changed":false}}`

func RoleUpdateRequest() domain.UpdateRoleRequest {
	name, description, key := " 审核员 ", " \t ", "key,  1"
	return domain.UpdateRoleRequest{RoleID: 10, Version: 9007199254740993, IdempotencyKey: &key, Body: domain.UpdateRoleBody{Name: &name, Description: &description}}
}

// UpdatedRole supplies a controlled command result, not a persistence simulator.
func UpdatedRole(r *rolev1.UpdateRoleRequest) *rolev1.UpdateRoleResponse {
	role := RoleSummary()
	role.Id = r.RoleId
	role.Version = *r.ExpectedRoleVersion
	if r.Name != nil {
		role.Name = *r.Name
	}
	if r.Description != nil {
		role.Description = nil
		if *r.Description != "" {
			value := *r.Description
			role.Description = &value
		}
	}
	return &rolev1.UpdateRoleResponse{Role: role, Changed: true}
}
