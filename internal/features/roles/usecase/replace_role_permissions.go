package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type ReplaceRolePermissions struct {
	gateway domain.ReplaceRolePermissionsGateway
}

func NewReplaceRolePermissions(gateway domain.ReplaceRolePermissionsGateway) (*ReplaceRolePermissions, error) {
	if gateway == nil {
		return nil, dictionary.ErrRolesUseCaseGatewayRequired
	}
	return &ReplaceRolePermissions{gateway: gateway}, nil
}

func (u *ReplaceRolePermissions) Execute(ctx context.Context, actor domain.Actor, request domain.ReplaceRolePermissionsRequest) (domain.ReplaceRolePermissionsResponse, error) {
	if ctx == nil || actor.UserID == 0 {
		return domain.ReplaceRolePermissionsResponse{}, common.ErrUnauthorized
	}
	if actor.MustChangePassword || !actor.Permissions[domain.PermissionUpdatePermission] {
		return domain.ReplaceRolePermissionsResponse{}, common.ErrForbidden
	}
	r, err := request.NormalizeAndValidate()
	if err != nil {
		return domain.ReplaceRolePermissionsResponse{}, err
	}
	// The backend owns eligibility, version ordering, no-op, replay and effects.
	target := r.RoleID
	out, err := u.gateway.ReplaceRolePermissions(ctx, r)
	if err != nil {
		return domain.ReplaceRolePermissionsResponse{}, err
	}
	if out.Role.ID != target {
		return domain.ReplaceRolePermissionsResponse{}, common.ErrInternalServerError
	}
	out.Role = out.Role.Clone()
	permissions := make([]domain.Permission, len(out.Permissions))
	copy(permissions, out.Permissions)
	out.Permissions = permissions
	return out, nil
}
