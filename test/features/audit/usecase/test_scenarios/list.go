package test_scenarios

import (
	"context"
	"errors"
	"testing"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	"github.com/siti-nabila/rest-orc/internal/features/audit/usecase"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type gateway struct {
	calls int
	ctx   context.Context
	q     domain.Query
	out   domain.Page
	err   error
}

func (g *gateway) ListAuditLogs(c context.Context, q domain.Query) (domain.Page, error) {
	g.calls++
	g.ctx = c
	g.q = q
	return g.out, g.err
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "audit exact authority before query semantics", Run: guards}, {Name: "audit one read original context and all nested result ownership", Run: list}}
}
func guards(t *testing.T) {
	if _, err := usecase.NewList(nil); err == nil {
		t.Fatal("nil gateway")
	}
	for _, tc := range []struct {
		a      domain.Actor
		nilCtx bool
		want   error
	}{
		{domain.Actor{}, false, common.ErrUnauthorized}, {domain.Actor{UserID: 2147483648}, false, common.ErrUnauthorized}, {domain.Actor{UserID: 17}, true, common.ErrUnauthorized},
		{domain.Actor{UserID: 17}, false, common.ErrForbidden}, {domain.Actor{UserID: 17, Permissions: map[string]bool{domain.ReadPermission: false}}, false, common.ErrForbidden},
		{domain.Actor{UserID: 17, Permissions: map[string]bool{"iam.audit.*": true, "iam.user.read": true, "iam.session.read": true, "iam.permission.read": true}}, false, common.ErrForbidden},
		{domain.Actor{UserID: 17, MustChangePassword: true, Permissions: map[string]bool{domain.ReadPermission: true}}, false, common.ErrForbidden},
	} {
		g := &gateway{}
		u, _ := usecase.NewList(g)
		var c context.Context = context.Background()
		if tc.nilCtx {
			c = nil
		}
		_, err := u.Execute(c, tc.a, domain.Input{"page": {"bad"}, "actor_user_id": {"17"}, "actor_service": {"admin"}})
		if !errors.Is(err, tc.want) || g.calls != 0 {
			t.Fatal(err, g.calls)
		}
	}
}
func list(t *testing.T) {
	text := "original"
	id := uint64(23)
	s := &domain.Snapshot{Name: &text, Description: &text, Address: &text, Phone: &text, CountryCode: &text, RoleIDs: []string{"18446744073709551615"}, PermissionCodes: []string{"legacy"}}
	g := &gateway{out: domain.Page{Items: []domain.Item{{ID: "9007199254740993", ActorUserID: &id, ActorService: &text, Reason: &text, RequestID: &text, TraceID: &text, SafeBefore: s, SafeAfter: s}}, Total: 5}}
	u, _ := usecase.NewList(g)
	a := domain.Actor{UserID: 17, Permissions: map[string]bool{domain.ReadPermission: true}}
	c, cancel := context.WithCancel(context.Background())
	defer cancel()
	out, err := u.Execute(c, a, domain.Input{"actor_user_id": {"00023"}, "actor_service": {" Svc "}, "occurred_from": {"2026-11-10T00:00:00.000000001Z"}})
	if err != nil || g.calls != 1 || g.ctx != c || *g.q.ActorUserID != 23 || g.q.ActorService != "Svc" || g.q.OccurredFrom.Nanosecond() != 1 {
		t.Fatal(out, err, g)
	}
	item := &out.Items[0]
	*item.ActorUserID = 99
	for _, p := range []*string{item.ActorService, item.Reason, item.RequestID, item.TraceID, item.SafeBefore.Name, item.SafeBefore.Description, item.SafeBefore.Address, item.SafeBefore.Phone, item.SafeBefore.CountryCode} {
		*p = "changed"
	}
	item.SafeBefore.RoleIDs[0] = "1"
	item.SafeBefore.PermissionCodes[0] = "changed"
	if id != 23 || text != "original" || s.RoleIDs[0] != "18446744073709551615" || s.PermissionCodes[0] != "legacy" || *item.SafeAfter.Name != "original" {
		t.Fatal("aliased output")
	}
	g.out = domain.Page{}
	out, err = u.Execute(c, a, nil)
	if err != nil || out.Items == nil {
		t.Fatal(out, err)
	}
	failure := errors.New("private dependency")
	g.err = failure
	if _, err = u.Execute(c, a, nil); err != failure {
		t.Fatal(err)
	}
	before := g.calls
	if _, err = u.Execute(c, a, domain.Input{"limit": {"bad"}}); err == nil || g.calls != before {
		t.Fatal(err, g.calls)
	}
}
