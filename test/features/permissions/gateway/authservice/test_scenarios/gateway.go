package test_scenarios

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/permissions/domain"
	gateway "github.com/siti-nabila/rest-orc/internal/features/permissions/gateway/authservice"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/metadata"
)

type permissionClient func(context.Context, *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error)

func (f permissionClient) ListPermissions(c context.Context, r *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error) {
	return f(c, r)
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "permission full page payload metadata text totals and ownership", Run: mapping}, {Name: "permission guards malformed successes no partial output and error identity", Run: failures}}
}
func mapping(t *testing.T) {
	if _, e := gateway.New(nil); e == nil {
		t.Fatal("nil client")
	}
	for _, search := range []string{"", "a b"} {
		for _, scope := range []string{"", "clm"} {
			t.Run(search+"/"+scope, func(t *testing.T) {
				q := domain.PermissionListQuery{Page: 2, Limit: 30, Keyword: search, LastID: " opaque+/=% ", ApplicationCode: scope}
				md := metadata.Pairs("authorization", "Bearer actor", "x-request-id", "app", "version", "old", "idempotency-key", "old", "idempotency-key", "old2")
				ctx := metadata.NewOutgoingContext(context.Background(), md)
				calls := 0
				r := fixtures.PermissionList()
				r.Meta = &paginatorv1.PageMeta{Page: 99, Limit: 30, Total: 9223372036854775807, TotalPages: 42, HasPrev: true, HasNext: false}
				r.NextCursor = "next+/="
				g, _ := gateway.New(permissionClient(func(c context.Context, in *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error) {
					calls++
					got, _ := metadata.FromOutgoingContext(c)
					want := md.Copy()
					want.Delete("version")
					want.Delete("idempotency-key")
					if !reflect.DeepEqual(got, want) || in.Query.Page != 2 || in.Query.Limit != 30 || in.Query.LastId != q.LastID || len(in.Query.Fields) != 0 || len(in.Query.Sort) != 1 || in.Query.Sort[0].Field != "id" || !in.Query.Sort[0].Desc || in.ApplicationCode != scope {
						t.Fatal(in, got)
					}
					if search == "" {
						if in.Query.Search != nil {
							t.Fatal("invented search")
						}
					} else if in.Query.Search.Keyword != search || !reflect.DeepEqual(in.Query.Search.Fields, []string{"keyword"}) || in.Query.Search.Mode != paginatorv1.SearchMode_SEARCH_MODE_FULL_TEXT_TRIGRAM {
						t.Fatal(in)
					}
					got.Set("authorization", "mutated")
					return r, nil
				}))
				out, e := g.ListPermissions(ctx, q)
				if e != nil || calls != 1 || out.Total != 9223372036854775807 || out.Page != 99 || out.TotalPages != 42 || !out.HasPrev || out.HasNext || out.NextCursor != "next+/=" {
					t.Fatal(out, e)
				}
				b, _ := json.Marshal(out.Items[0])
				if string(b) != fixtures.PermissionJSON {
					t.Fatal(string(b))
				}
				out.Items[0].Code = "mutated"
				if r.Items[0].Code != "clm.document.read" {
					t.Fatal("result alias")
				}
				r.Items[0].Id = 2147483647
				r.Items[0].ApplicationId = 2147483647
				r.Items[0].ApplicationCode = "iam"
				r.Items[0].Code = "iam"
				out, e = g.ListPermissions(ctx, q)
				if e != nil || out.Items[0].ApplicationID != 2147483647 || out.Items[0].Code != "iam" {
					t.Fatal(out, e)
				}
				for _, total := range []int64{0, 42} {
					r.Items = nil
					r.Meta.Total = total
					r.Meta.TotalPages = 0
					out, e = g.ListPermissions(ctx, q)
					if e != nil || out.Items == nil || len(out.Items) != 0 || out.Total != total || out.Page != 99 {
						t.Fatal(out, e)
					}
				}
				if md.Get("authorization")[0] != "Bearer actor" || len(md.Get("idempotency-key")) != 2 {
					t.Fatal("input mutation")
				}
			})
		}
	}
}
func failures(t *testing.T) {
	calls := 0
	r := fixtures.PermissionList()
	var failure error
	g, _ := gateway.New(permissionClient(func(c context.Context, _ *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error) {
		calls++
		return r, failure
	}))
	q, _ := domain.ParsePermissionListQuery(nil)
	ctx := context.Background()
	if _, e := g.ListPermissions(nil, q); e == nil {
		t.Fatal("nil context")
	}
	bad := q
	bad.Page = 0
	if _, e := g.ListPermissions(ctx, bad); e == nil || calls != 0 {
		t.Fatal("guard dispatch")
	}
	for _, mutate := range []func(*permissionv1.ListPermissionsResponse){func(r *permissionv1.ListPermissionsResponse) { r.Meta = nil }, func(r *permissionv1.ListPermissionsResponse) { r.Meta.Page = 0 }, func(r *permissionv1.ListPermissionsResponse) { r.Meta.Limit = 0 }, func(r *permissionv1.ListPermissionsResponse) { r.Meta.Limit = 101 }, func(r *permissionv1.ListPermissionsResponse) { r.Meta.Total = -1 }, func(r *permissionv1.ListPermissionsResponse) { r.Meta.TotalPages = -1 }, func(r *permissionv1.ListPermissionsResponse) { r.Items = append(r.Items, nil) }, func(r *permissionv1.ListPermissionsResponse) {
		r.Items = append(r.Items, &permissionv1.PermissionItem{Id: 0, ApplicationId: 5})
	}, func(r *permissionv1.ListPermissionsResponse) { r.Items[0].Id = 2147483648 }, func(r *permissionv1.ListPermissionsResponse) { r.Items[0].ApplicationId = 2147483648 }, func(r *permissionv1.ListPermissionsResponse) { r.Items[0].ApplicationId = 0 }} {
		r = fixtures.PermissionList()
		mutate(r)
		before := calls
		out, e := g.ListPermissions(ctx, q)
		if !errors.Is(e, common.ErrInternalServerError) || out.Items != nil || calls != before+1 {
			t.Fatal(out, e)
		}
	}
	r = nil
	if _, e := g.ListPermissions(ctx, q); !errors.Is(e, common.ErrInternalServerError) {
		t.Fatal(e)
	}
	for _, e := range []error{common.ErrForbidden, common.ErrNotFound, common.ErrInternalServerError, context.Canceled, context.DeadlineExceeded} {
		failure = e
		before := calls
		out, got := g.ListPermissions(ctx, q)
		if got != e || out.Items != nil || calls != before+1 {
			t.Fatal(out, got)
		}
	}
}
