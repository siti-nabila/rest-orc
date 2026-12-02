package authservice

import (
	"context"
	"strconv"
	"time"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
)

type AccessEvaluationClient interface {
	EvaluateAccess(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error)
}
type Gateway struct{ client AccessEvaluationClient }

func New(c AccessEvaluationClient) (*Gateway, error) {
	if c == nil {
		return nil, dictionary.ErrAuthorizationGatewayClientRequired
	}
	return &Gateway{client: c}, nil
}
func (g *Gateway) EvaluateAccess(ctx context.Context, expectedSelf uint64, input domain.Query) (domain.Decision, error) {
	if ctx == nil {
		return domain.Decision{}, dictionary.ErrAuthorizationGatewayContextRequired
	}
	if !domain.ValidUserID(expectedSelf) {
		return domain.Decision{}, common.ErrUnauthorized
	}
	q, err := input.NormalizeAndValidate()
	if err != nil {
		return domain.Decision{}, err
	}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	r, err := g.client.EvaluateAccess(metadata.NewOutgoingContext(ctx, md), &authorizationv1.EvaluateAccessRequest{ApplicationCode: q.ApplicationCode, PermissionCode: q.PermissionCode})
	if err != nil {
		return domain.Decision{}, err
	}
	return safeDecision(r, expectedSelf)
}

// Backend owns current session, namespace, policy and its evaluation snapshot.
// Project complete safe values; never repair, refetch or resolve from Me.
func safeDecision(r *authorizationv1.EvaluateAccessResponse, self uint64) (domain.Decision, error) {
	if r == nil || r.EvaluatedAt == nil || r.EvaluatedAt.CheckValid() != nil {
		return domain.Decision{}, common.ErrInternalServerError
	}
	var reason string
	switch r.Reason {
	case authorizationv1.AccessDecisionReason_ACCESS_DECISION_REASON_ALLOWED:
		reason = domain.ReasonAllowed
	case authorizationv1.AccessDecisionReason_ACCESS_DECISION_REASON_PERMISSION_MISSING:
		reason = domain.ReasonPermissionMissing
	case authorizationv1.AccessDecisionReason_ACCESS_DECISION_REASON_APPLICATION_INACTIVE:
		reason = domain.ReasonApplicationInactive
	case authorizationv1.AccessDecisionReason_ACCESS_DECISION_REASON_APPLICATION_ACCESS_REQUIRED:
		reason = domain.ReasonApplicationAccessRequired
	default:
		return domain.Decision{}, common.ErrInternalServerError
	}
	out := domain.Decision{Allowed: r.Allowed, Reason: reason, UserID: r.UserId, SID: r.Sid, UserVersion: strconv.FormatUint(r.UserVersion, 10), EvaluatedAt: r.EvaluatedAt.AsTime().UTC().Format(time.RFC3339Nano)}
	if err := out.Validate(self); err != nil {
		return domain.Decision{}, err
	}
	return out, nil
}
