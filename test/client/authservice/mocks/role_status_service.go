package mocks

import (
	"context"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"google.golang.org/grpc"
)

type RoleStatusService struct {
	Change func(context.Context, *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error)
}

func (s *RoleStatusService) ChangeRoleStatus(c context.Context, r *rolev1.ChangeRoleStatusRequest, _ ...grpc.CallOption) (*rolev1.ChangeRoleStatusResponse, error) {
	if s.Change == nil {
		panic("unexpected ChangeRoleStatus")
	}
	return s.Change(c, r)
}
