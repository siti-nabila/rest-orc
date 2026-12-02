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

type replacementGateway func(context.Context, domain.ReplaceRolePermissionsRequest) (domain.ReplaceRolePermissionsResponse, error)

func (g replacementGateway) ReplaceRolePermissions(ctx context.Context, r domain.ReplaceRolePermissionsRequest) (domain.ReplaceRolePermissionsResponse, error) {
	return g(ctx, r)
}
func PermissionReplacementScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "exact permission update authority single dispatch and ownership", Run: replacementUsecase}}
}
func replacementUsecase(t *testing.T) {
	if _, err := usecase.NewReplaceRolePermissions(nil); err == nil {
		t.Fatal("nil gateway")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	var failure error
	description := "original"
	response := domain.ReplaceRolePermissionsResponse{Role: domain.Role{ID: 10, Description: &description}, Permissions: []domain.Permission{{ID: 7, Code: "clm.contract.read"}}}
	u, _ := usecase.NewReplaceRolePermissions(replacementGateway(func(c context.Context, r domain.ReplaceRolePermissionsRequest) (domain.ReplaceRolePermissionsResponse, error) {
		calls++
		if c != ctx || r.RoleID != 10 || r.Version != 9007199254740993 || r.IdempotencyKey != "key,  1" || r.Permissions == nil || len(r.Permissions.Codes) != 1 || r.Permissions.Codes[0] != "clm.contract.read" || *r.Reason != "调整审核权限" {
			t.Fatal(r)
		}
		r.Permissions.Codes[0] = "mutated"
		*r.Reason = "mutated"
		return response, failure
	}))
	actor := domain.Actor{UserID: 7, Permissions: map[string]bool{domain.PermissionUpdatePermission: true}}
	if _, err := u.Execute(nil, actor, domain.ReplaceRolePermissionsRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, domain.Actor{}, domain.ReplaceRolePermissionsRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	for _, grant := range []string{"", "admin", "*", "iam.role.*", "iam.role.permission.*", "iam.role.update", "iam.role.create", "iam.role.read", "iam.permission.read", "iam.user.role.grant", "iam.user.application.grant"} {
		a := actor
		a.Permissions = map[string]bool{grant: true}
		if _, err := u.Execute(ctx, a, domain.ReplaceRolePermissionsRequest{}); err != common.ErrForbidden {
			t.Fatal(grant, err)
		}
	}
	a := actor
	a.MustChangePassword = true
	if _, err := u.Execute(ctx, a, domain.ReplaceRolePermissionsRequest{}); err != common.ErrForbidden {
		t.Fatal(err)
	}
	a = actor
	a.Permissions = map[string]bool{domain.PermissionUpdatePermission: false}
	if _, err := u.Execute(ctx, a, domain.ReplaceRolePermissionsRequest{}); err != common.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, actor, domain.ReplaceRolePermissionsRequest{}); err == nil || calls != 0 {
		t.Fatal(err, calls)
	}
	r := shared.RolePermissionReplacementRequest()
	out, err := u.Execute(ctx, actor, r)
	if err != nil || out.Changed || out.Role.ID != 10 || calls != 1 || r.Permissions.Codes[0] != " clm.contract.read " || *r.Reason != " 调整审核权限 \t " {
		t.Fatal(out, err, calls)
	}
	*out.Role.Description = "caller"
	out.Permissions[0].Code = "caller"
	if description != "original" || response.Permissions[0].Code != "clm.contract.read" {
		t.Fatal("result aliases dependency")
	}
	for _, e := range []error{common.ErrForbidden, common.ErrNotFound, common.ErrInternalServerError, context.Canceled, context.DeadlineExceeded} {
		failure = e
		before := calls
		got, err := u.Execute(ctx, actor, r)
		if err != e || calls != before+1 || got.Role.ID != 0 {
			t.Fatal(got, err)
		}
	}
	failure = nil
	response.Role.ID = 11
	if _, err := u.Execute(ctx, actor, r); err != common.ErrInternalServerError {
		t.Fatal(err)
	}
}
