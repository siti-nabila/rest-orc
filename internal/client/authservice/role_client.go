package authservice

import (
	"context"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc"
)

// RoleCatalogService isolates only the generated role reads on the existing transport.
type RoleCatalogService interface {
	ListRoles(context.Context, *rolev1.ListRolesRequest, ...grpc.CallOption) (*rolev1.ListRolesResponse, error)
	GetRole(context.Context, *rolev1.GetRoleRequest, ...grpc.CallOption) (*rolev1.GetRoleResponse, error)
}

func NewWithRoleCatalogService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, userCreation UserCreationService, roles RoleCatalogService) (*Client, error) {
	c, err := NewWithUserCreationService(transport, service, profile, password, session, self, admin, detail, status, userProfile, userCreation)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		return nil, dictionary.ErrRoleCatalogServiceRequired
	}
	c.roleCatalogService = roles
	return c, nil
}
func (c *Client) ListRoles(ctx context.Context, r *rolev1.ListRolesRequest) (*rolev1.ListRolesResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if r == nil {
		return nil, dictionary.ErrListRolesRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	out, err := c.roleCatalogService.ListRoles(child, r)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, dictionary.ErrListRolesResponseRequired
	}
	return out, nil
}
func (c *Client) GetRole(ctx context.Context, r *rolev1.GetRoleRequest) (*rolev1.GetRoleResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if r == nil {
		return nil, dictionary.ErrGetRoleRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	out, err := c.roleCatalogService.GetRole(child, r)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, dictionary.ErrGetRoleResponseRequired
	}
	return out, nil
}

// RoleCreationService is independent of read-only role catalog consumers.
type RoleCreationService interface {
	CreateRole(context.Context, *rolev1.CreateRoleRequest, ...grpc.CallOption) (*rolev1.CreateRoleResponse, error)
}

// NewWithRoleCreationService preserves all earlier seams on the shared transport.
func NewWithRoleCreationService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, creation UserCreationService, roles RoleCatalogService, assignments UserRoleManagementService, applications ApplicationCatalogService, reads UserApplicationAccessService, commands ApplicationAccessService, permissions PermissionCatalogService, roleCreation RoleCreationService) (*Client, error) {
	c, err := NewWithPermissionCatalogService(transport, service, profile, password, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions)
	if err != nil {
		return nil, err
	}
	if roleCreation == nil {
		return nil, dictionary.ErrRoleCreationServiceRequired
	}
	c.roleCreationService = roleCreation
	return c, nil
}

func (c *Client) CreateRole(ctx context.Context, request *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if request == nil {
		return nil, dictionary.ErrCreateRoleRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	result, err := c.roleCreationService.CreateRole(child, request)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, dictionary.ErrCreateRoleResponseRequired
	}
	return result, nil
}

// RoleUpdateService isolates updates without expanding read or creation seams.
type RoleUpdateService interface {
	UpdateRole(context.Context, *rolev1.UpdateRoleRequest, ...grpc.CallOption) (*rolev1.UpdateRoleResponse, error)
}

// NewWithRoleUpdateService retains all earlier injections on the shared transport.
func NewWithRoleUpdateService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, creation UserCreationService, roles RoleCatalogService, assignments UserRoleManagementService, applications ApplicationCatalogService, reads UserApplicationAccessService, commands ApplicationAccessService, permissions PermissionCatalogService, roleCreation RoleCreationService, roleUpdate RoleUpdateService) (*Client, error) {
	c, err := NewWithRoleCreationService(transport, service, profile, password, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, roleCreation)
	if err != nil {
		return nil, err
	}
	if roleUpdate == nil {
		return nil, dictionary.ErrRoleUpdateServiceRequired
	}
	c.roleUpdateService = roleUpdate
	return c, nil
}

func (c *Client) UpdateRole(ctx context.Context, request *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if request == nil {
		return nil, dictionary.ErrUpdateRoleRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	result, err := c.roleUpdateService.UpdateRole(child, request)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, dictionary.ErrUpdateRoleResponseRequired
	}
	return result, nil
}

// RoleStatusService leaves information update and read consumers unchanged.
type RoleStatusService interface {
	ChangeRoleStatus(context.Context, *rolev1.ChangeRoleStatusRequest, ...grpc.CallOption) (*rolev1.ChangeRoleStatusResponse, error)
}

// NewWithRoleStatusService retains every earlier injection on the shared transport.
func NewWithRoleStatusService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, creation UserCreationService, roles RoleCatalogService, assignments UserRoleManagementService, applications ApplicationCatalogService, reads UserApplicationAccessService, commands ApplicationAccessService, permissions PermissionCatalogService, roleCreation RoleCreationService, roleUpdate RoleUpdateService, roleStatus RoleStatusService) (*Client, error) {
	c, err := NewWithRoleUpdateService(transport, service, profile, password, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, roleCreation, roleUpdate)
	if err != nil {
		return nil, err
	}
	if roleStatus == nil {
		return nil, dictionary.ErrRoleStatusServiceRequired
	}
	c.roleStatusService = roleStatus
	return c, nil
}

func (c *Client) ChangeRoleStatus(ctx context.Context, request *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if request == nil {
		return nil, dictionary.ErrChangeRoleStatusRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	result, err := c.roleStatusService.ChangeRoleStatus(child, request)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, dictionary.ErrChangeRoleStatusResponseRequired
	}
	return result, nil
}

// RolePermissionReplacementService keeps other role command and read seams independent.
type RolePermissionReplacementService interface {
	ReplaceRolePermissions(context.Context, *rolev1.ReplaceRolePermissionsRequest, ...grpc.CallOption) (*rolev1.ReplaceRolePermissionsResponse, error)
}

// NewWithRolePermissionReplacementService retains every earlier injection on the shared transport.
func NewWithRolePermissionReplacementService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, creation UserCreationService, roles RoleCatalogService, assignments UserRoleManagementService, applications ApplicationCatalogService, reads UserApplicationAccessService, commands ApplicationAccessService, permissions PermissionCatalogService, roleCreation RoleCreationService, roleUpdate RoleUpdateService, roleStatus RoleStatusService, rolePermissionReplacement RolePermissionReplacementService) (*Client, error) {
	c, err := NewWithRoleStatusService(transport, service, profile, password, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, roleCreation, roleUpdate, roleStatus)
	if err != nil {
		return nil, err
	}
	if rolePermissionReplacement == nil {
		return nil, dictionary.ErrRolePermissionReplacementServiceRequired
	}
	c.rolePermissionReplacementService = rolePermissionReplacement
	return c, nil
}

func (c *Client) ReplaceRolePermissions(ctx context.Context, request *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if request == nil {
		return nil, dictionary.ErrReplaceRolePermissionsRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	result, err := c.rolePermissionReplacementService.ReplaceRolePermissions(child, request)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, dictionary.ErrReplaceRolePermissionsResponseRequired
	}
	return result, nil
}
