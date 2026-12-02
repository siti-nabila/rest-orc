package test_scenarios

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/usecase"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

type gateway func(context.Context, uint64, domain.Query) (domain.Decision, error)

func (f gateway) EvaluateAccess(c context.Context, id uint64, q domain.Query) (domain.Decision, error) {
	return f(c, id, q)
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "identity restriction input precedence exact call and self result", Run: evaluate}}
}
func evaluate(t *testing.T) {
	if _, e := usecase.NewEvaluate(nil); e == nil {
		t.Fatal("nilgateway")
	}
	calls := 0
	var current context.Context
	var result struct{ Data domain.Decision }
	_ = json.Unmarshal([]byte(fixtures.AccessDecisionBody), &result)
	var failure error
	g := gateway(func(c context.Context, id uint64, q domain.Query) (domain.Decision, error) {
		calls++
		if c != current || id != 17 || q.ApplicationCode != "clm" || q.PermissionCode != "clm.document.read" {
			t.Error(c, id, q)
		}
		return result.Data, failure
	})
	u, _ := usecase.NewEvaluate(g)
	c, cancel := context.WithCancel(context.Background())
	defer cancel()
	current = c
	for _, bad := range []struct {
		c    context.Context
		a    domain.Actor
		want error
	}{{nil, domain.Actor{UserID: 17}, common.ErrUnauthorized}, {c, domain.Actor{}, common.ErrUnauthorized}, {c, domain.Actor{UserID: 2147483648}, common.ErrUnauthorized}, {c, domain.Actor{UserID: 17, MustChangePassword: true}, common.ErrForbidden}} {
		if _, e := u.Execute(bad.c, bad.a, domain.Input{"application_code": {"BAD"}}); !errors.Is(e, bad.want) || calls != 0 {
			t.Fatal(e, calls)
		}
	}
	input := domain.Input{"application_code": {" clm "}, "permission_code": {" clm.document.read "}, "user_id": {"99"}, "sid": {"forged"}, "namespace": {"iam"}}
	for _, permissions := range []map[string]bool{nil, {"clm.document.read": false}, {"iam.audit.read": true}, {"clm.document.read": true}} {
		current = requestauth.WithPrincipal(c, requestauth.Principal{ID: 17, Permissions: permissions})
		out, e := u.Execute(current, domain.Actor{UserID: 17}, input)
		if e != nil || out != result.Data {
			t.Fatal(out, e)
		}
	}
	before := calls
	if _, e := u.Execute(current, domain.Actor{UserID: 17}, nil); e == nil || calls != before {
		t.Fatal(e, calls)
	}
	result.Data.UserID = 18
	if _, e := u.Execute(current, domain.Actor{UserID: 17}, input); !errors.Is(e, common.ErrInternalServerError) {
		t.Fatal(e)
	}
	result.Data.UserID = 17
	failure = errors.New("private dependency")
	if _, e := u.Execute(current, domain.Actor{UserID: 17}, input); e != failure {
		t.Fatal(e)
	}
}
