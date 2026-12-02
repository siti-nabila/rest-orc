package authservice

import (
	"context"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc"
)

// AuditLogService keeps the generated audit read separate from existing SDK seams.
type AuditLogService interface {
	ListAuditLogs(context.Context, *auditv1.ListAuditLogsRequest, ...grpc.CallOption) (*auditv1.ListAuditLogsResponse, error)
}

// NewWithAuditLogService retains every earlier injection on the shared connection.
func NewWithAuditLogService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, creation UserCreationService, roles RoleCatalogService, assignments UserRoleManagementService, applications ApplicationCatalogService, reads UserApplicationAccessService, commands ApplicationAccessService, permissions PermissionCatalogService, roleCreation RoleCreationService, roleUpdate RoleUpdateService, roleStatus RoleStatusService, rolePermissionReplacement RolePermissionReplacementService, effective EffectivePermissionsService, audit AuditLogService) (*Client, error) {
	c, err := NewWithEffectivePermissionsService(transport, service, profile, password, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, roleCreation, roleUpdate, roleStatus, rolePermissionReplacement, effective)
	if err != nil {
		return nil, err
	}
	if audit == nil {
		return nil, dictionary.ErrAuditLogServiceRequired
	}
	c.auditLogService = audit
	return c, nil
}
func (c *Client) ListAuditLogs(ctx context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if r == nil {
		return nil, dictionary.ErrListAuditLogsRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	out, err := c.auditLogService.ListAuditLogs(child, r)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, dictionary.ErrListAuditLogsResponseRequired
	}
	return out, nil
}
