package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type List struct{ gateway domain.ListAuditLogsGateway }

func NewList(g domain.ListAuditLogsGateway) (*List, error) {
	if g == nil {
		return nil, dictionary.ErrAuditUseCaseGatewayRequired
	}
	return &List{gateway: g}, nil
}
func (u *List) Execute(ctx context.Context, a domain.Actor, input domain.Input) (domain.Page, error) {
	if ctx == nil || a.UserID == 0 || a.UserID > 2147483647 {
		return domain.Page{}, common.ErrUnauthorized
	}
	if a.MustChangePassword || !a.Permissions[domain.ReadPermission] {
		return domain.Page{}, common.ErrForbidden
	}
	q, err := domain.ParseQuery(input)
	if err != nil {
		return domain.Page{}, err
	}
	// Actor filters describe history. Only the verified current actor authorizes
	// this read; the backend owns its own fresh authority/total/items snapshot.
	out, err := u.gateway.ListAuditLogs(ctx, q)
	if err != nil {
		return domain.Page{}, err
	}
	return out.Clone(), nil
}
