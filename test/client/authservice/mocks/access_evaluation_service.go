package mocks

import (
	"context"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	"google.golang.org/grpc"
)

type AccessEvaluationService struct {
	Evaluate func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error)
}

func (s *AccessEvaluationService) EvaluateAccess(c context.Context, r *authorizationv1.EvaluateAccessRequest, _ ...grpc.CallOption) (*authorizationv1.EvaluateAccessResponse, error) {
	if s.Evaluate == nil {
		panic("unexpected EvaluateAccess")
	}
	return s.Evaluate(c, r)
}
