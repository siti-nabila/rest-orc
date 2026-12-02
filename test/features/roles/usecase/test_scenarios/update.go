package test_scenarios

import (
	"context"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/internal/features/roles/usecase"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"testing"
)

type updateGateway func(context.Context, domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error)

func (g updateGateway) UpdateRole(c context.Context, r domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error) {
	return g(c, r)
}
func UpdateScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "exact update authority context one dispatch and independent result", Run: updateUseCase}}
}
func updateUseCase(t *testing.T) {
	if _, err := usecase.NewUpdateRole(nil); err == nil {
		t.Fatal("nil gateway")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	var failure error
	text := "historical"
	result := domain.UpdateRoleResponse{Role: domain.Role{ID: 10, Description: &text, CreatedAt: &text, UpdatedAt: &text}}
	u, _ := usecase.NewUpdateRole(updateGateway(func(c context.Context, r domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error) {
		calls++
		if c != ctx || r.RoleID != 10 || r.Version != 9007199254740993 || *r.Body.Name != "审核员" || *r.Body.Description != "" || *r.IdempotencyKey != "key,  1" {
			t.Fatal(r)
		}
		*r.Body.Name = "mutated"
		*r.IdempotencyKey = "mutated"
		return result, failure
	}))
	actor := domain.Actor{UserID: 7, Permissions: map[string]bool{domain.UpdatePermission: true}}
	if _, err := u.Execute(nil, actor, domain.UpdateRoleRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, domain.Actor{}, domain.UpdateRoleRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	for _, grant := range []string{"", "admin", "*", "iam.role.*", "iam.role.read", "iam.role.create", "iam.role.permission.update", "iam.permission.read", "iam.user.update"} {
		a := actor
		a.Permissions = map[string]bool{grant: true}
		if _, err := u.Execute(ctx, a, domain.UpdateRoleRequest{}); err != common.ErrForbidden {
			t.Fatal(grant, err)
		}
	}
	a := actor
	a.Permissions = map[string]bool{domain.UpdatePermission: false}
	if _, err := u.Execute(ctx, a, domain.UpdateRoleRequest{}); err != common.ErrForbidden {
		t.Fatal(err)
	}
	a = actor
	a.MustChangePassword = true
	if _, err := u.Execute(ctx, a, domain.UpdateRoleRequest{}); err != common.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, actor, domain.UpdateRoleRequest{}); err == nil || calls != 0 {
		t.Fatal(err, calls)
	}
	r := shared.RoleUpdateRequest()
	out, err := u.Execute(ctx, actor, r)
	if err != nil || calls != 1 || out.Changed || *r.Body.Name != " 审核员 " || *r.IdempotencyKey != "key,  1" {
		t.Fatal(out, err, calls)
	}
	*out.Role.Description = "mutation"
	*out.Role.CreatedAt = "mutation"
	*out.Role.UpdatedAt = "mutation"
	if text != "historical" {
		t.Fatal("response alias")
	}
	for _, e := range []error{common.ErrForbidden, common.ErrNotFound, context.Canceled, context.DeadlineExceeded, common.ErrInternalServerError} {
		failure = e
		before := calls
		got, err := u.Execute(ctx, actor, r)
		if err != e || calls != before+1 || got.Role.ID != 0 {
			t.Fatal(got, err)
		}
	}
	failure = nil
	result.Role.ID = 11
	if _, err := u.Execute(ctx, actor, r); err != common.ErrInternalServerError {
		t.Fatal(err)
	}
}
