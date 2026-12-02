package mocks

import (
	"context"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
)

type RoleServer struct {
	rolev1.UnimplementedRoleServiceServer
}

func (*RoleServer) ListRoles(context.Context, *rolev1.ListRolesRequest) (*rolev1.ListRolesResponse, error) {
	return shared.RoleList(), nil
}
func (*RoleServer) GetRole(context.Context, *rolev1.GetRoleRequest) (*rolev1.GetRoleResponse, error) {
	return shared.RoleDetail(), nil
}

func (*RoleServer) CreateRole(_ context.Context, r *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
	return shared.CreatedRole(r), nil
}

func (*RoleServer) UpdateRole(_ context.Context, r *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
	return shared.UpdatedRole(r), nil
}

func (*RoleServer) ChangeRoleStatus(_ context.Context, r *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
	result := shared.RoleStatusResult(r)
	result.Changed = true
	return result, nil
}

func (*RoleServer) ReplaceRolePermissions(_ context.Context, r *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
	out := shared.ReplacedRolePermissions(r)
	out.Changed = true
	return out, nil
}
