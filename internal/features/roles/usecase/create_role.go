package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type CreateRole struct{ gateway domain.CreateRoleGateway }

func NewCreateRole(gateway domain.CreateRoleGateway) (*CreateRole, error) {
	if gateway == nil {
		return nil, dictionary.ErrRolesUseCaseGatewayRequired
	}
	return &CreateRole{gateway: gateway}, nil
}

func (u *CreateRole) Execute(ctx context.Context, actor domain.Actor, request domain.CreateRoleRequest) (domain.Detail, error) {
	if ctx == nil || actor.UserID == 0 {
		return domain.Detail{}, common.ErrUnauthorized
	}
	if actor.MustChangePassword || !actor.Permissions[domain.CreatePermission] {
		return domain.Detail{}, common.ErrForbidden
	}
	normalized, err := request.NormalizeAndValidate()
	if err != nil {
		return domain.Detail{}, err
	}
	out, err := u.gateway.CreateRole(ctx, normalized)
	if err != nil {
		return domain.Detail{}, err
	}
	out.Role = out.Role.Clone()
	permissions := make([]domain.Permission, len(out.Permissions))
	copy(permissions, out.Permissions)
	out.Permissions = permissions
	return out, nil
}
