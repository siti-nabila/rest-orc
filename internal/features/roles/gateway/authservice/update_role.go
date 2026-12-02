package authservice

import (
	"context"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type RoleUpdateClient interface {
	UpdateRole(context.Context, *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error)
}

type RoleUpdateGateway struct{ client RoleUpdateClient }

func NewRoleUpdate(client RoleUpdateClient) (*RoleUpdateGateway, error) {
	if client == nil {
		return nil, dictionary.ErrRolesGatewayClientRequired
	}
	return &RoleUpdateGateway{client: client}, nil
}

func (g *RoleUpdateGateway) UpdateRole(ctx context.Context, request domain.UpdateRoleRequest) (domain.UpdateRoleResponse, error) {
	if ctx == nil {
		return domain.UpdateRoleResponse{}, dictionary.ErrRolesGatewayContextRequired
	}
	if err := request.Validate(); err != nil {
		return domain.UpdateRoleResponse{}, err
	}
	target, version := request.RoleID, request.Version
	payload := &rolev1.UpdateRoleRequest{RoleId: target, ExpectedRoleVersion: &version, FieldMask: &fieldmaskpb.FieldMask{}}
	if request.Body.Name != nil {
		value := *request.Body.Name
		payload.Name = &value
		payload.FieldMask.Paths = append(payload.FieldMask.Paths, "name")
	}
	if request.Body.Description != nil {
		value := *request.Body.Description
		payload.Description = &value
		payload.FieldMask.Paths = append(payload.FieldMask.Paths, "description")
	}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	if request.IdempotencyKey != nil {
		md.Set("idempotency-key", *request.IdempotencyKey)
	}
	result, err := g.client.UpdateRole(metadata.NewOutgoingContext(ctx, md), payload)
	if err != nil {
		return domain.UpdateRoleResponse{}, err
	}
	if result == nil {
		return domain.UpdateRoleResponse{}, common.ErrInternalServerError
	}
	role, err := safeRole(result.Role)
	if err != nil {
		return domain.UpdateRoleResponse{}, err
	}
	if role.ID != target {
		return domain.UpdateRoleResponse{}, common.ErrInternalServerError
	}
	// This can be an original retained result; never refetch or infer current state.
	return domain.UpdateRoleResponse{Role: role, Changed: result.Changed}, nil
}
