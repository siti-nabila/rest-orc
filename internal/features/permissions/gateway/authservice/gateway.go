package authservice

import (
	"context"

	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/permissions/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
)

type PermissionCatalogClient interface {
	ListPermissions(context.Context, *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error)
}
type PermissionCatalogGateway struct{ client PermissionCatalogClient }

func New(c PermissionCatalogClient) (*PermissionCatalogGateway, error) {
	if c == nil {
		return nil, dictionary.ErrPermissionsGatewayClientRequired
	}
	return &PermissionCatalogGateway{client: c}, nil
}
func (g *PermissionCatalogGateway) ListPermissions(ctx context.Context, q domain.PermissionListQuery) (domain.PermissionPage[domain.Permission], error) {
	if ctx == nil {
		return domain.PermissionPage[domain.Permission]{}, dictionary.ErrPermissionsGatewayContextRequired
	}
	if err := q.Validate(); err != nil {
		return domain.PermissionPage[domain.Permission]{}, err
	}
	page := &paginatorv1.PageQuery{Page: q.Page, Limit: q.Limit, LastId: q.LastID, Sort: []*paginatorv1.Sort{{Field: "id", Desc: true}}}
	if q.Keyword != "" {
		page.Search = &paginatorv1.Search{Fields: []string{"keyword"}, Keyword: q.Keyword, Mode: paginatorv1.SearchMode_SEARCH_MODE_FULL_TEXT_TRIGRAM}
	}
	request := &permissionv1.ListPermissionsRequest{Query: page, ApplicationCode: q.ApplicationCode}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	r, err := g.client.ListPermissions(metadata.NewOutgoingContext(ctx, md), request)
	if err != nil {
		return domain.PermissionPage[domain.Permission]{}, err
	}
	if r == nil || r.Meta == nil {
		return domain.PermissionPage[domain.Permission]{}, common.ErrInternalServerError
	}
	m := r.Meta
	if m.Page < 1 || m.Limit < 1 || m.Limit > 100 || m.Total < 0 || m.TotalPages < 0 {
		return domain.PermissionPage[domain.Permission]{}, common.ErrInternalServerError
	}
	items := make([]domain.Permission, len(r.Items))
	for i, item := range r.Items {
		if item == nil || item.Id == 0 || item.Id > 2147483647 || item.ApplicationId == 0 || item.ApplicationId > 2147483647 {
			return domain.PermissionPage[domain.Permission]{}, common.ErrInternalServerError
		}
		items[i] = domain.Permission{ID: item.Id, Code: item.Code, ApplicationID: item.ApplicationId, ApplicationCode: item.ApplicationCode, Description: item.Description}
	}
	return domain.PermissionPage[domain.Permission]{
		Items: items, Total: m.Total, Page: m.Page, Limit: m.Limit, TotalPages: m.TotalPages,
		HasNext: m.HasNext, HasPrev: m.HasPrev, NextCursor: r.NextCursor,
	}, nil
}
