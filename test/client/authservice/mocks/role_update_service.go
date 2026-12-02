package mocks

import (
	"context"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"google.golang.org/grpc"
)

type RoleUpdateService struct {
	Update func(context.Context, *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error)
}

func (s *RoleUpdateService) UpdateRole(c context.Context, r *rolev1.UpdateRoleRequest, _ ...grpc.CallOption) (*rolev1.UpdateRoleResponse, error) {
	if s.Update == nil {
		panic("unexpected UpdateRole")
	}
	return s.Update(c, r)
}
