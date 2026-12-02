package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/users/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type GetMyEffectivePermissions struct {
	gateway domain.GetMyEffectivePermissionsGateway
}
type GetUserEffectivePermissions struct {
	gateway domain.GetUserEffectivePermissionsGateway
}

func NewGetMyEffectivePermissions(g domain.GetMyEffectivePermissionsGateway) (*GetMyEffectivePermissions, error) {
	if g == nil {
		return nil, dictionary.ErrUsersUseCaseGatewayRequired
	}
	return &GetMyEffectivePermissions{gateway: g}, nil
}

func NewGetUserEffectivePermissions(g domain.GetUserEffectivePermissionsGateway) (*GetUserEffectivePermissions, error) {
	if g == nil {
		return nil, dictionary.ErrUsersUseCaseGatewayRequired
	}
	return &GetUserEffectivePermissions{gateway: g}, nil
}

func authorizeEffectivePermissions(ctx context.Context, a domain.EffectivePermissionsActor) error {
	if ctx == nil || domain.ValidateUserDetailID(a.UserID) != nil {
		return common.ErrUnauthorized
	}
	if a.MustChangePassword {
		return common.ErrForbidden
	}
	return nil
}

func (u *GetMyEffectivePermissions) Execute(ctx context.Context, a domain.EffectivePermissionsActor, input domain.EffectivePermissionsInput) (domain.EffectivePermissions, error) {
	if err := authorizeEffectivePermissions(ctx, a); err != nil {
		return domain.EffectivePermissions{}, err
	}
	q, err := domain.ParseEffectivePermissionsQuery(input)
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	// Me supplies identity, not this independently authoritative descriptive view.
	out, err := u.gateway.GetMyEffectivePermissions(ctx, a.UserID, q)
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	return ownEffectivePermissions(out, a.UserID)
}

func (u *GetUserEffectivePermissions) Execute(ctx context.Context, a domain.EffectivePermissionsActor, r domain.UserEffectivePermissionsRequest) (domain.EffectivePermissions, error) {
	if err := authorizeEffectivePermissions(ctx, a); err != nil {
		return domain.EffectivePermissions{}, err
	}
	if !a.Permissions[domain.UserReadPermission] {
		return domain.EffectivePermissions{}, common.ErrForbidden
	}
	id, q, err := r.NormalizeAndValidate()
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	out, err := u.gateway.GetUserEffectivePermissions(ctx, id, q)
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	return ownEffectivePermissions(out, id)
}

func ownEffectivePermissions(out domain.EffectivePermissions, target uint64) (domain.EffectivePermissions, error) {
	if out.UserID != target {
		return domain.EffectivePermissions{}, common.ErrInternalServerError
	}
	permissions := make([]domain.EffectivePermission, len(out.Permissions))
	for i, p := range out.Permissions {
		permissions[i] = p
		permissions[i].Roles = append([]domain.EffectivePermissionRole{}, p.Roles...)
	}
	out.Permissions = permissions
	return out, nil
}
