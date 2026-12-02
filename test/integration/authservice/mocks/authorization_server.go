package mocks

import (
	"context"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
)

type AuthorizationServer struct {
	authorizationv1.UnimplementedAuthorizationServiceServer
}

func (*AuthorizationServer) EvaluateAccess(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
	return shared.AccessDecisionResponse(17), nil
}
