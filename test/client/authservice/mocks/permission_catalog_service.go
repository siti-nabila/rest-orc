package mocks

import (
	"context"

	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	"google.golang.org/grpc"
)

type PermissionCatalogService struct {
	List func(context.Context, *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error)
}

func (s *PermissionCatalogService) ListPermissions(c context.Context, r *permissionv1.ListPermissionsRequest, _ ...grpc.CallOption) (*permissionv1.ListPermissionsResponse, error) {
	if s.List == nil {
		panic("unexpected ListPermissions")
	}
	return s.List(c, r)
}
