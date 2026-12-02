package test_scenarios

import (
	"context"
	"errors"
	"testing"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/users/domain"
	"github.com/siti-nabila/rest-orc/internal/features/users/usecase"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type effectiveGateway struct {
	method string
	calls  int
	ctx    context.Context
	id     uint64
	q      domain.EffectivePermissionsQuery
	result domain.EffectivePermissions
	err    error
}

func (g *effectiveGateway) GetMyEffectivePermissions(c context.Context, id uint64, q domain.EffectivePermissionsQuery) (domain.EffectivePermissions, error) {
	g.method = "self"
	return g.read(c, id, q)
}
func (g *effectiveGateway) GetUserEffectivePermissions(c context.Context, id uint64, q domain.EffectivePermissionsQuery) (domain.EffectivePermissions, error) {
	g.method = "target"
	return g.read(c, id, q)
}
func (g *effectiveGateway) read(c context.Context, id uint64, q domain.EffectivePermissionsQuery) (domain.EffectivePermissions, error) {
	g.calls++
	g.ctx = c
	g.id = id
	g.q = q
	return g.result, g.err
}

func EffectivePermissionsScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "effective self and target authorization calls errors ownership", Run: effectivePermissionUsecases}}
}
func effectivePermissionUsecases(t *testing.T) {
	if _, err := usecase.NewGetMyEffectivePermissions(nil); err == nil {
		t.Fatal("nil self gateway")
	}
	if _, err := usecase.NewGetUserEffectivePermissions(nil); err == nil {
		t.Fatal("nil target gateway")
	}
	for _, self := range []bool{true, false} {
		for _, tc := range []struct {
			a          domain.EffectivePermissionsActor
			nilContext bool
			want       error
		}{
			{domain.EffectivePermissionsActor{}, false, common.ErrUnauthorized},
			{domain.EffectivePermissionsActor{UserID: 2147483648}, false, common.ErrUnauthorized},
			{domain.EffectivePermissionsActor{UserID: 17}, true, common.ErrUnauthorized},
			{domain.EffectivePermissionsActor{UserID: 17, MustChangePassword: true, Permissions: map[string]bool{domain.UserReadPermission: true}}, false, common.ErrForbidden},
		} {
			g := &effectiveGateway{}
			var ctx context.Context = context.Background()
			if tc.nilContext {
				ctx = nil
			}
			_, err := executeEffective(t, self, g, ctx, tc.a, "bad", domain.EffectivePermissionsInput{"application_code": {"Bad"}})
			if !errors.Is(err, tc.want) || g.calls != 0 {
				t.Fatal(self, err, g.calls)
			}
		}
		for _, grants := range []map[string]bool{nil, {domain.UserReadPermission: false}, {"iam.user.*": true, "iam.user": true, "iam.role.read": true, "iam.permission.read": true, "iam.session.read": true}, {domain.UserReadPermission: true}} {
			a := domain.EffectivePermissionsActor{UserID: 17, Permissions: grants}
			id := uint64(23)
			if self {
				id = 17
			}
			g := &effectiveGateway{result: domain.EffectivePermissions{UserID: id, Version: "9007199254740993", Permissions: []domain.EffectivePermission{{Code: "sales.invoice.read", Roles: []domain.EffectivePermissionRole{{RoleID: 10, Code: "original"}}}}}}
			ctx, cancel := context.WithCancel(context.Background())
			out, err := executeEffective(t, self, g, ctx, a, "00023", domain.EffectivePermissionsInput{"application_code": {" sales "}})
			cancel()
			if !self && !grants[domain.UserReadPermission] {
				if !errors.Is(err, common.ErrForbidden) || g.calls != 0 {
					t.Fatal(err, g.calls)
				}
				continue
			}
			if err != nil || g.calls != 1 || g.ctx != ctx || g.id != id || g.q.ApplicationCode != "sales" || out.Version != "9007199254740993" {
				t.Fatal(out, err, g)
			}
			out.Permissions[0].Code = "changed"
			out.Permissions[0].Roles[0].Code = "changed"
			if g.result.Permissions[0].Code != "sales.invoice.read" || g.result.Permissions[0].Roles[0].Code != "original" {
				t.Fatal("aliased output")
			}
			failure := errors.New("dependency")
			g.err = failure
			if _, err = executeEffective(t, self, g, context.Background(), a, "23", nil); err != failure {
				t.Fatal(err)
			}
			g.err = nil
			g.result.UserID = 99
			if _, err = executeEffective(t, self, g, context.Background(), a, "23", nil); !errors.Is(err, common.ErrInternalServerError) {
				t.Fatal(err)
			}
			before := g.calls
			if _, err = executeEffective(t, self, g, context.Background(), a, "bad", domain.EffectivePermissionsInput{"application_code": {"Bad"}}); err == nil || g.calls != before {
				t.Fatal(err, g.calls)
			}
			g.result = domain.EffectivePermissions{UserID: id}
			out, err = executeEffective(t, self, g, context.Background(), a, "23", nil)
			if err != nil || out.Permissions == nil {
				t.Fatal(out, err)
			}
		}
	}
	// A numeric self target is still an administrative read.
	g := &effectiveGateway{}
	_, err := executeEffective(t, false, g, context.Background(), domain.EffectivePermissionsActor{UserID: 17}, "17", nil)
	if !errors.Is(err, common.ErrForbidden) || g.calls != 0 {
		t.Fatal(err)
	}
}
func executeEffective(t *testing.T, self bool, g *effectiveGateway, c context.Context, a domain.EffectivePermissionsActor, id string, input domain.EffectivePermissionsInput) (domain.EffectivePermissions, error) {
	t.Helper()
	if self {
		u, _ := usecase.NewGetMyEffectivePermissions(g)
		return u.Execute(c, a, input)
	}
	u, _ := usecase.NewGetUserEffectivePermissions(g)
	return u.Execute(c, a, domain.UserEffectivePermissionsRequest{UserID: id, Input: input})
}
