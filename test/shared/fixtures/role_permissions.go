package fixtures

import (
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
)

const RolePermissionReplacementBody = `{"permissions":{"codes":[" clm.contract.read ","clm.contract.read"]},"reason":" 调整审核权限 \t "}`
const RolePermissionReplacementJSON = `{"code":"SS","message":"Role permissions replaced successfully.","data":{"role":` + RoleJSON + `,"permissions":` + RolePermissionsJSON + `,"changed":false}}`

func RolePermissionReplacementRequest() domain.ReplaceRolePermissionsRequest {
	reason := " 调整审核权限 \t "
	return domain.ReplaceRolePermissionsRequest{RoleID: 10, Permissions: &domain.PermissionSet{Codes: []string{" clm.contract.read ", "clm.contract.read"}}, Reason: &reason, Version: 9007199254740993, IdempotencyKey: "key,  1"}
}

func ReplacedRolePermissions(r *rolev1.ReplaceRolePermissionsRequest) *rolev1.ReplaceRolePermissionsResponse {
	role := RoleSummary()
	role.Id = r.RoleId
	role.Version = *r.ExpectedRoleVersion
	permissions := make([]*permissionv1.PermissionItem, len(r.Permissions.Codes))
	for i, code := range r.Permissions.Codes {
		permissions[i] = &permissionv1.PermissionItem{Id: uint64(i + 7), ApplicationId: role.ApplicationId, ApplicationCode: role.ApplicationCode, Code: code, Description: "Read contracts"}
	}
	return &rolev1.ReplaceRolePermissionsResponse{Role: role, Permissions: permissions, Changed: false}
}
