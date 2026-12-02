package usecase

import (
	"context"

	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
)

type Evaluate struct{ gateway domain.EvaluateAccessGateway }

func NewEvaluate(g domain.EvaluateAccessGateway) (*Evaluate, error) {
	if g == nil {
		return nil, dictionary.ErrAuthorizationUseCaseGatewayRequired
	}
	return &Evaluate{gateway: g}, nil
}
func (u *Evaluate) Execute(ctx context.Context, actor domain.Actor, input domain.Input) (domain.Decision, error) {
	if ctx == nil || !domain.ValidUserID(actor.UserID) {
		return domain.Decision{}, common.ErrUnauthorized
	}
	if actor.MustChangePassword {
		return domain.Decision{}, common.ErrForbidden
	}
	q, err := domain.ParseQuery(input)
	if err != nil {
		return domain.Decision{}, err
	}
	// Me establishes self identity; its descriptive permissions never decide this
	// read. Backend rechecks current session/namespace within its own snapshot.
	out, err := u.gateway.EvaluateAccess(ctx, actor.UserID, q)
	if err != nil {
		return domain.Decision{}, err
	}
	if err = out.Validate(actor.UserID); err != nil {
		return domain.Decision{}, err
	}
	return out, nil
}
