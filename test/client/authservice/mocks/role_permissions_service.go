package mocks

import (
	"context"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"google.golang.org/grpc"
)

type RolePermissionReplacementService struct {
	Replace func(context.Context, *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error)
}

func (s *RolePermissionReplacementService) ReplaceRolePermissions(c context.Context, r *rolev1.ReplaceRolePermissionsRequest, _ ...grpc.CallOption) (*rolev1.ReplaceRolePermissionsResponse, error) {
	if s.Replace == nil {
		panic("unexpected ReplaceRolePermissions")
	}
	return s.Replace(c, r)
}
