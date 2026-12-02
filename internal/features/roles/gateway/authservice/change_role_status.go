package authservice

import (
	"context"
	"strconv"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
)

type RoleStatusClient interface {
	ChangeRoleStatus(context.Context, *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error)
}
type RoleStatusGateway struct{ client RoleStatusClient }

func NewRoleStatus(client RoleStatusClient) (*RoleStatusGateway, error) {
	if client == nil {
		return nil, dictionary.ErrRolesGatewayClientRequired
	}
	return &RoleStatusGateway{client: client}, nil
}

func (g *RoleStatusGateway) ChangeRoleStatus(ctx context.Context, request domain.ChangeRoleStatusRequest) (domain.ChangeRoleStatusResponse, error) {
	if ctx == nil {
		return domain.ChangeRoleStatusResponse{}, dictionary.ErrRolesGatewayContextRequired
	}
	r, err := request.NormalizeAndValidate()
	if err != nil {
		return domain.ChangeRoleStatusResponse{}, err
	}
	target, status, version := r.RoleID, *r.Status, r.Version
	payloadStatus := status
	payload := &rolev1.ChangeRoleStatusRequest{RoleId: target, Status: &payloadStatus, Reason: *r.Reason, ExpectedRoleVersion: &version}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	md.Set("idempotency-key", r.IdempotencyKey)
	result, err := g.client.ChangeRoleStatus(metadata.NewOutgoingContext(ctx, md), payload)
	if err != nil {
		return domain.ChangeRoleStatusResponse{}, err
	}
	if result == nil || !domain.ValidateID(result.RoleId) || result.RoleId != target || result.Status != status || result.Version == 0 || result.Version > 9223372036854775807 {
		return domain.ChangeRoleStatusResponse{}, common.ErrInternalServerError
	}
	// Retained results are original command outcomes, not current mutable state.
	return domain.ChangeRoleStatusResponse{RoleID: result.RoleId, Status: result.Status, Version: strconv.FormatUint(result.Version, 10), Changed: result.Changed}, nil
}
