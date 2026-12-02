package mocks

import (
	"context"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
)

type PermissionServer struct {
	permissionv1.UnimplementedPermissionServiceServer
}

func (*PermissionServer) ListPermissions(context.Context, *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error) {
	return shared.PermissionList(), nil
}
