package test_scenarios

import (
	"context"
	"testing"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/internal/features/roles/usecase"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type creationGateway func(context.Context, domain.CreateRoleRequest) (domain.Detail, error)

func (g creationGateway) CreateRole(c context.Context, r domain.CreateRoleRequest) (domain.Detail, error) {
	return g(c, r)
}

func CreationScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "create-only authority before validation one command original context and owned result", Run: creationUseCase}}
}
func creationUseCase(t *testing.T) {
	if _, err := usecase.NewCreateRole(nil); err == nil {
		t.Fatal("nil gateway")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	var failure error
	text := " legacy "
	result := domain.Detail{Role: domain.Role{ID: 10, Version: "1", Description: &text, CreatedAt: &text}, Permissions: []domain.Permission{{ID: 7, Code: "clm.contract.read"}}}
	u, _ := usecase.NewCreateRole(creationGateway(func(c context.Context, r domain.CreateRoleRequest) (domain.Detail, error) {
		calls++
		if c != ctx || *r.Body.Code != "clm.reviewer" || *r.Body.Name != "审核员" || r.Body.Description == nil || *r.Body.Description != "" || len(r.Body.PermissionCodes) != 2 {
			t.Fatal(r)
		}
		*r.Body.Name = "dependency mutation"
		r.Body.PermissionCodes[0] = "changed"
		return result, failure
	}))
	actor := domain.Actor{UserID: 17, Permissions: map[string]bool{domain.CreatePermission: true}}
	if _, err := u.Execute(nil, actor, domain.CreateRoleRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, domain.Actor{}, domain.CreateRoleRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	for _, grant := range []string{"", "admin", "*", "iam.role.*", "iam.role", "iam.role.read", "iam.role.update", "iam.role.permission.update", "iam.permission.read", "iam.user.role.grant", "iam.user.application.grant"} {
		a := actor
		a.Permissions = map[string]bool{grant: true}
		if _, err := u.Execute(ctx, a, domain.CreateRoleRequest{}); err != common.ErrForbidden || calls != 0 {
			t.Fatal(grant, err)
		}
	}
	a := actor
	a.MustChangePassword = true
	if _, err := u.Execute(ctx, a, domain.CreateRoleRequest{}); err != common.ErrForbidden || calls != 0 {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, actor, domain.CreateRoleRequest{}); err == nil || calls != 0 {
		t.Fatal("invalid dispatch")
	}
	input := shared.RoleCreationRequest()
	out, err := u.Execute(ctx, actor, input)
	if err != nil || calls != 1 || out.Role.ID != 10 || *input.Body.Name != " 审核员 " || input.Body.PermissionCodes[0] != "clm.contract.update" {
		t.Fatal(out, err)
	}
	*out.Role.Description = "changed"
	*out.Role.CreatedAt = "changed"
	out.Permissions[0].Code = "changed"
	if text != " legacy " || result.Permissions[0].Code != "clm.contract.read" {
		t.Fatal("result alias")
	}
	for _, e := range []error{common.ErrForbidden, common.ErrNotFound, common.ErrInternalServerError, context.Canceled, context.DeadlineExceeded} {
		failure = e
		before := calls
		if out, err := u.Execute(ctx, actor, input); err != e || calls != before+1 || out.Role.ID != 0 {
			t.Fatal(out, err)
		}
	}
	failure = nil
	result.Permissions = nil
	if out, err := u.Execute(ctx, actor, input); err != nil || out.Permissions == nil {
		t.Fatal(out, err)
	}
}
