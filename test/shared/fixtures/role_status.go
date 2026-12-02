package fixtures

import (
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
)

const RoleStatusBody = `{"status":"DISABLED","reason":" 暂停审核员 \t "}`
const RoleStatusJSON = `{"code":"SS","message":"Role status changed successfully.","data":{"role_id":10,"status":"DISABLED","version":"9007199254740993","changed":false}}`

func RoleStatusRequest() domain.ChangeRoleStatusRequest {
	status, reason := "DISABLED", " 暂停审核员 \t "
	return domain.ChangeRoleStatusRequest{RoleID: 10, Status: &status, Reason: &reason, Version: 9007199254740993, IdempotencyKey: "key,  1"}
}

func RoleStatusResult(r *rolev1.ChangeRoleStatusRequest) *rolev1.ChangeRoleStatusResponse {
	return &rolev1.ChangeRoleStatusResponse{RoleId: r.RoleId, Status: *r.Status, Version: *r.ExpectedRoleVersion, Changed: false}
}
