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

type statusGateway func(context.Context, domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error)

func (g statusGateway) ChangeRoleStatus(c context.Context, r domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error) {
	return g(c, r)
}
func StatusScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "status exact update authority before validation same-state dispatch and ownership", Run: statusUsecase}}
}
func statusUsecase(t *testing.T) {
	if _, err := usecase.NewChangeRoleStatus(nil); err == nil {
		t.Fatal("nil gateway")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	var failure error
	response := domain.ChangeRoleStatusResponse{RoleID: 10, Status: "DISABLED", Version: "9007199254740993", Changed: false}
	u, _ := usecase.NewChangeRoleStatus(statusGateway(func(c context.Context, r domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error) {
		calls++
		if c != ctx || r.RoleID != 10 || r.Version != 9007199254740993 || r.IdempotencyKey != "key,  1" || *r.Status != "DISABLED" || *r.Reason != "暂停审核员" {
			t.Fatal(r)
		}
		*r.Status = "ACTIVE"
		*r.Reason = "mutated"
		return response, failure
	}))
	actor := domain.Actor{UserID: 7, Permissions: map[string]bool{domain.UpdatePermission: true}}
	if _, err := u.Execute(nil, actor, domain.ChangeRoleStatusRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, domain.Actor{}, domain.ChangeRoleStatusRequest{}); err != common.ErrUnauthorized {
		t.Fatal(err)
	}
	for _, grant := range []string{"", "admin", "*", "iam.role.*", "iam.role", "iam.role.read", "iam.role.create", "iam.role.permission.update", "iam.user.status.update", "iam.user.role.grant", "iam.user.application.grant"} {
		a := actor
		a.Permissions = map[string]bool{grant: true}
		if _, err := u.Execute(ctx, a, domain.ChangeRoleStatusRequest{}); err != common.ErrForbidden {
			t.Fatal(grant, err)
		}
	}
	a := actor
	a.Permissions = map[string]bool{domain.UpdatePermission: false}
	if _, err := u.Execute(ctx, a, domain.ChangeRoleStatusRequest{}); err != common.ErrForbidden {
		t.Fatal(err)
	}
	a = actor
	a.MustChangePassword = true
	if _, err := u.Execute(ctx, a, domain.ChangeRoleStatusRequest{}); err != common.ErrForbidden {
		t.Fatal(err)
	}
	if _, err := u.Execute(ctx, actor, domain.ChangeRoleStatusRequest{}); err == nil || calls != 0 {
		t.Fatal(err, calls)
	}
	r := shared.RoleStatusRequest()
	out, err := u.Execute(ctx, actor, r)
	if err != nil || out != response || calls != 1 || *r.Status != "DISABLED" || *r.Reason != " 暂停审核员 \t " {
		t.Fatal(out, err, calls)
	}
	for _, e := range []error{common.ErrForbidden, common.ErrNotFound, common.ErrInternalServerError, context.Canceled, context.DeadlineExceeded} {
		failure = e
		before := calls
		got, err := u.Execute(ctx, actor, r)
		if err != e || calls != before+1 || got.RoleID != 0 {
			t.Fatal(got, err)
		}
	}
	failure = nil
	response.RoleID = 11
	if _, err := u.Execute(ctx, actor, r); err != common.ErrInternalServerError {
		t.Fatal(err)
	}
	response.RoleID = 10
	response.Status = "ACTIVE"
	if _, err := u.Execute(ctx, actor, r); err != common.ErrInternalServerError {
		t.Fatal(err)
	}
}
