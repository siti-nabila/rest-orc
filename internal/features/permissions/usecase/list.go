package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/permissions/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type PermissionCatalogList struct{ gateway domain.PermissionListGateway }

func NewList(g domain.PermissionListGateway) (*PermissionCatalogList, error) {
	if g == nil {
		return nil, dictionary.ErrPermissionsUseCaseGatewayRequired
	}
	return &PermissionCatalogList{gateway: g}, nil
}
func (u *PermissionCatalogList) Execute(ctx context.Context, a domain.PermissionActor, input domain.PermissionListInput) (domain.PermissionPage[domain.Permission], error) {
	if ctx == nil || a.UserID == 0 {
		return domain.PermissionPage[domain.Permission]{}, common.ErrUnauthorized
	}
	if a.MustChangePassword || !a.Permissions[domain.ReadPermission] {
		return domain.PermissionPage[domain.Permission]{}, common.ErrForbidden
	}
	q, err := domain.ParsePermissionListQuery(input)
	if err != nil {
		return domain.PermissionPage[domain.Permission]{}, err
	}
	out, err := u.gateway.ListPermissions(ctx, q)
	if err != nil {
		return domain.PermissionPage[domain.Permission]{}, err
	}
	items := make([]domain.Permission, len(out.Items))
	copy(items, out.Items)
	out.Items = items
	return out, nil
}
