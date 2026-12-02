package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type ChangeRoleStatus struct {
	gateway domain.ChangeRoleStatusGateway
}

func NewChangeRoleStatus(gateway domain.ChangeRoleStatusGateway) (*ChangeRoleStatus, error) {
	if gateway == nil {
		return nil, dictionary.ErrRolesUseCaseGatewayRequired
	}
	return &ChangeRoleStatus{gateway: gateway}, nil
}

func (u *ChangeRoleStatus) Execute(ctx context.Context, actor domain.Actor, request domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error) {
	if ctx == nil || actor.UserID == 0 {
		return domain.ChangeRoleStatusResponse{}, common.ErrUnauthorized
	}
	if actor.MustChangePassword || !actor.Permissions[domain.UpdatePermission] {
		return domain.ChangeRoleStatusResponse{}, common.ErrForbidden
	}
	r, err := request.NormalizeAndValidate()
	if err != nil {
		return domain.ChangeRoleStatusResponse{}, err
	}
	target, status := r.RoleID, *r.Status
	result, err := u.gateway.ChangeRoleStatus(ctx, r)
	if err != nil {
		return domain.ChangeRoleStatusResponse{}, err
	}
	if result.RoleID != target || result.Status != status {
		return domain.ChangeRoleStatusResponse{}, common.ErrInternalServerError
	}
	return result, nil
}
