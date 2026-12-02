package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type UpdateRole struct{ gateway domain.UpdateRoleGateway }

func NewUpdateRole(gateway domain.UpdateRoleGateway) (*UpdateRole, error) {
	if gateway == nil {
		return nil, dictionary.ErrRolesUseCaseGatewayRequired
	}
	return &UpdateRole{gateway: gateway}, nil
}

func (u *UpdateRole) Execute(ctx context.Context, actor domain.Actor, request domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error) {
	if ctx == nil || actor.UserID == 0 {
		return domain.UpdateRoleResponse{}, common.ErrUnauthorized
	}
	if actor.MustChangePassword || !actor.Permissions[domain.UpdatePermission] {
		return domain.UpdateRoleResponse{}, common.ErrForbidden
	}
	normalized, err := request.NormalizeAndValidate()
	if err != nil {
		return domain.UpdateRoleResponse{}, err
	}
	result, err := u.gateway.UpdateRole(ctx, normalized)
	if err != nil {
		return domain.UpdateRoleResponse{}, err
	}
	if result.Role.ID != request.RoleID {
		return domain.UpdateRoleResponse{}, common.ErrInternalServerError
	}
	result.Role = result.Role.Clone()
	return result, nil
}
