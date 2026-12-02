package authservice

import (
	"context"
	"slices"
	"strings"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
)

type RolePermissionReplacementClient interface {
	ReplaceRolePermissions(context.Context, *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error)
}

type RolePermissionReplacementGateway struct {
	client RolePermissionReplacementClient
}

func NewRolePermissionReplacement(client RolePermissionReplacementClient) (*RolePermissionReplacementGateway, error) {
	if client == nil {
		return nil, dictionary.ErrRolesGatewayClientRequired
	}
	return &RolePermissionReplacementGateway{client: client}, nil
}

func (g *RolePermissionReplacementGateway) ReplaceRolePermissions(ctx context.Context, request domain.ReplaceRolePermissionsRequest) (domain.ReplaceRolePermissionsResponse, error) {
	if ctx == nil {
		return domain.ReplaceRolePermissionsResponse{}, dictionary.ErrRolesGatewayContextRequired
	}
	r, err := request.NormalizeAndValidate()
	if err != nil {
		return domain.ReplaceRolePermissionsResponse{}, err
	}
	target, version := r.RoleID, r.Version
	selected := slices.Clone(r.Permissions.Codes)
	payload := &rolev1.ReplaceRolePermissionsRequest{RoleId: target, Permissions: &rolev1.PermissionSet{Codes: slices.Clone(selected)}, Reason: *r.Reason, ExpectedRoleVersion: &version}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	md.Set("idempotency-key", r.IdempotencyKey)
	result, err := g.client.ReplaceRolePermissions(metadata.NewOutgoingContext(ctx, md), payload)
	if err != nil {
		return domain.ReplaceRolePermissionsResponse{}, err
	}
	return safeReplacementResult(result, target, selected)
}

// The command might already have committed. Never refetch, retry or compensate
// a malformed success; retained responses are the original command's result.
func safeReplacementResult(result *rolev1.ReplaceRolePermissionsResponse, target uint64, selected []string) (domain.ReplaceRolePermissionsResponse, error) {
	if result == nil {
		return domain.ReplaceRolePermissionsResponse{}, common.ErrInternalServerError
	}
	role, err := safeRole(result.Role)
	if err != nil {
		return domain.ReplaceRolePermissionsResponse{}, err
	}
	if role.ID != target || len(result.Permissions) != len(selected) {
		return domain.ReplaceRolePermissionsResponse{}, common.ErrInternalServerError
	}
	expected := make(map[string]bool, len(selected))
	for _, code := range selected {
		expected[code] = true
	}
	ids, codes := map[uint64]bool{}, map[string]bool{}
	permissions := make([]domain.Permission, len(result.Permissions))
	for i, p := range result.Permissions {
		if p == nil || !domain.ValidateID(p.Id) || p.ApplicationId != role.ApplicationID || p.ApplicationCode != role.ApplicationCode || !strings.HasPrefix(p.Code, role.ApplicationCode+".") || ids[p.Id] || codes[p.Code] || !expected[p.Code] {
			return domain.ReplaceRolePermissionsResponse{}, common.ErrInternalServerError
		}
		ids[p.Id], codes[p.Code] = true, true
		permissions[i] = domain.Permission{ID: p.Id, ApplicationID: p.ApplicationId, ApplicationCode: p.ApplicationCode, Code: p.Code, Description: p.Description}
	}
	return domain.ReplaceRolePermissionsResponse{Role: role, Permissions: permissions, Changed: result.Changed}, nil
}
