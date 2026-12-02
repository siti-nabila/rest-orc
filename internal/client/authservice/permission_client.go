package authservice

import (
	"context"

	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc"
)

// PermissionCatalogService contains only the catalog read on the existing connection.
type PermissionCatalogService interface {
	ListPermissions(context.Context, *permissionv1.ListPermissionsRequest, ...grpc.CallOption) (*permissionv1.ListPermissionsResponse, error)
}

// NewWithPermissionCatalogService preserves old constructor guards and SDK defaults.
func NewWithPermissionCatalogService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, creation UserCreationService, roles RoleCatalogService, assignments UserRoleManagementService, applications ApplicationCatalogService, reads UserApplicationAccessService, commands ApplicationAccessService, permissions PermissionCatalogService) (*Client, error) {
	c, err := NewWithApplicationAccessServices(transport, service, profile, password, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands)
	if err != nil {
		return nil, err
	}
	if permissions == nil {
		return nil, dictionary.ErrPermissionCatalogServiceRequired
	}
	c.permissionCatalogService = permissions
	return c, nil
}
func (c *Client) ListPermissions(ctx context.Context, r *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if r == nil {
		return nil, dictionary.ErrListPermissionsRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	out, err := c.permissionCatalogService.ListPermissions(child, r)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, dictionary.ErrListPermissionsResponseRequired
	}
	return out, nil
}
