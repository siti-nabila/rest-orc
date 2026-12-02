package authservice

import (
	"context"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc"
)

// AccessEvaluationService is the one generated AuthorizationService method.
type AccessEvaluationService interface {
	EvaluateAccess(context.Context, *authorizationv1.EvaluateAccessRequest, ...grpc.CallOption) (*authorizationv1.EvaluateAccessResponse, error)
}

// NewWithAccessEvaluationService preserves earlier injections and defaults on
// the shared connection; only the new evaluation seam is replaced here.
func NewWithAccessEvaluationService(transport *grpcclient.Client, service Service, profile ProfileService, password PasswordService, session SessionService, self SelfSessionService, admin AdminSessionService, detail UserDetailService, status UserStatusService, userProfile UserProfileService, creation UserCreationService, roles RoleCatalogService, assignments UserRoleManagementService, applications ApplicationCatalogService, reads UserApplicationAccessService, commands ApplicationAccessService, permissions PermissionCatalogService, roleCreation RoleCreationService, roleUpdate RoleUpdateService, roleStatus RoleStatusService, rolePermissionReplacement RolePermissionReplacementService, effective EffectivePermissionsService, audit AuditLogService, evaluation AccessEvaluationService) (*Client, error) {
	c, err := NewWithAuditLogService(transport, service, profile, password, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, roleCreation, roleUpdate, roleStatus, rolePermissionReplacement, effective, audit)
	if err != nil {
		return nil, err
	}
	if evaluation == nil {
		return nil, dictionary.ErrAccessEvaluationServiceRequired
	}
	c.accessEvaluationService = evaluation
	return c, nil
}
func (c *Client) EvaluateAccess(ctx context.Context, r *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
	if ctx == nil {
		return nil, dictionary.ErrGRPCAuthRequestContextRequired
	}
	if r == nil {
		return nil, dictionary.ErrEvaluateAccessRequestRequired
	}
	child, cancel := c.transport.RequestContext(ctx)
	defer cancel()
	out, err := c.accessEvaluationService.EvaluateAccess(child, r)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, dictionary.ErrEvaluateAccessResponseRequired
	}
	return out, nil
}
