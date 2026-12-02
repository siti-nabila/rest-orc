package authservice

import (
	"context"
	"slices"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
)

type RoleCreationClient interface {
	CreateRole(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error)
}

type RoleCreationGateway struct{ client RoleCreationClient }

func NewRoleCreation(client RoleCreationClient) (*RoleCreationGateway, error) {
	if client == nil {
		return nil, dictionary.ErrRolesGatewayClientRequired
	}
	return &RoleCreationGateway{client: client}, nil
}

func (g *RoleCreationGateway) CreateRole(ctx context.Context, request domain.CreateRoleRequest) (domain.Detail, error) {
	if ctx == nil {
		return domain.Detail{}, dictionary.ErrRolesGatewayContextRequired
	}
	if err := request.Validate(); err != nil {
		return domain.Detail{}, err
	}
	b := request.Body
	app, code := *b.ApplicationCode, *b.Code
	selected := slices.Clone(b.PermissionCodes)
	payload := &rolev1.CreateRoleRequest{ApplicationCode: app, Code: code, Name: *b.Name, PermissionCodes: slices.Clone(selected)}
	if b.Description != nil {
		value := *b.Description
		payload.Description = &value
	}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	md.Set("idempotency-key", request.IdempotencyKey)
	result, err := g.client.CreateRole(metadata.NewOutgoingContext(ctx, md), payload)
	if err != nil {
		return domain.Detail{}, err
	}
	return safeCreationResult(result, app, code, selected)
}

// Creation/replay returns the original snapshot. A malformed success may already
// be committed, so this mapping never retries, refetches or compensates it.
func safeCreationResult(result *rolev1.CreateRoleResponse, app, code string, selected []string) (domain.Detail, error) {
	if result == nil {
		return domain.Detail{}, common.ErrInternalServerError
	}
	role, err := safeRole(result.Role)
	if err != nil {
		return domain.Detail{}, err
	}
	if role.Code != code || role.ApplicationCode != app || role.Status != "ACTIVE" || role.IsSystem || role.Version != "1" {
		return domain.Detail{}, common.ErrInternalServerError
	}
	expected := make(map[string]bool, len(selected))
	for _, value := range selected {
		expected[value] = true
	}
	if len(result.Permissions) != len(expected) {
		return domain.Detail{}, common.ErrInternalServerError
	}
	ids, codes := map[uint64]bool{}, map[string]bool{}
	permissions := make([]domain.Permission, len(result.Permissions))
	for i, p := range result.Permissions {
		if p == nil || !domain.ValidateID(p.Id) || p.ApplicationId != role.ApplicationID || p.ApplicationCode != role.ApplicationCode || ids[p.Id] || codes[p.Code] || !expected[p.Code] {
			return domain.Detail{}, common.ErrInternalServerError
		}
		ids[p.Id], codes[p.Code] = true, true
		permissions[i] = domain.Permission{ID: p.Id, ApplicationID: p.ApplicationId, ApplicationCode: p.ApplicationCode, Code: p.Code, Description: p.Description}
	}
	return domain.Detail{Role: role, Permissions: permissions}, nil
}
