package mocks

import (
	"context"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"google.golang.org/grpc"
)

type RoleCreationService struct {
	Create func(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error)
}

func (s *RoleCreationService) CreateRole(c context.Context, r *rolev1.CreateRoleRequest, _ ...grpc.CallOption) (*rolev1.CreateRoleResponse, error) {
	if s.Create == nil {
		panic("unexpected CreateRole")
	}
	return s.Create(c, r)
}
