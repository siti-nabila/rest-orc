package mocks

import (
	"context"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"google.golang.org/grpc"
)

type EffectivePermissionsService struct {
	Self   func(context.Context, *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error)
	Target func(context.Context, *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error)
}

func (s *EffectivePermissionsService) GetMyEffectivePermissions(ctx context.Context, r *userv1.GetMyEffectivePermissionsRequest, _ ...grpc.CallOption) (*userv1.GetEffectivePermissionsResponse, error) {
	return s.Self(ctx, r)
}
func (s *EffectivePermissionsService) GetUserEffectivePermissions(ctx context.Context, r *userv1.GetUserEffectivePermissionsRequest, _ ...grpc.CallOption) (*userv1.GetEffectivePermissionsResponse, error) {
	return s.Target(ctx, r)
}
