package authservice

import (
	"context"
	"strconv"
	"strings"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/users/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
)

type EffectivePermissionsClient interface {
	GetMyEffectivePermissions(context.Context, *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error)
	GetUserEffectivePermissions(context.Context, *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error)
}

type EffectivePermissionsGateway struct{ client EffectivePermissionsClient }

func NewEffectivePermissions(client EffectivePermissionsClient) (*EffectivePermissionsGateway, error) {
	if client == nil {
		return nil, dictionary.ErrUsersGatewayClientRequired
	}
	return &EffectivePermissionsGateway{client: client}, nil
}

func effectiveReadContext(ctx context.Context, target uint64, q domain.EffectivePermissionsQuery) (context.Context, error) {
	if ctx == nil {
		return nil, dictionary.ErrUsersGatewayContextRequired
	}
	if err := domain.ValidateUserDetailID(target); err != nil {
		return nil, err
	}
	if err := q.Validate(); err != nil {
		return nil, err
	}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	return metadata.NewOutgoingContext(ctx, md), nil
}

func (g *EffectivePermissionsGateway) GetMyEffectivePermissions(ctx context.Context, expectedSelf uint64, q domain.EffectivePermissionsQuery) (domain.EffectivePermissions, error) {
	outgoing, err := effectiveReadContext(ctx, expectedSelf, q)
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	r, err := g.client.GetMyEffectivePermissions(outgoing, &userv1.GetMyEffectivePermissionsRequest{ApplicationCode: q.ApplicationCode})
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	if r != nil && r.UserStatus != "ACTIVE" {
		return domain.EffectivePermissions{}, common.ErrInternalServerError
	}
	return safeEffectivePermissions(r, expectedSelf, q.ApplicationCode)
}

func (g *EffectivePermissionsGateway) GetUserEffectivePermissions(ctx context.Context, target uint64, q domain.EffectivePermissionsQuery) (domain.EffectivePermissions, error) {
	outgoing, err := effectiveReadContext(ctx, target, q)
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	r, err := g.client.GetUserEffectivePermissions(outgoing, &userv1.GetUserEffectivePermissionsRequest{UserId: target, ApplicationCode: q.ApplicationCode})
	if err != nil {
		return domain.EffectivePermissions{}, err
	}
	return safeEffectivePermissions(r, target, q.ApplicationCode)
}

// The backend owns contribution eligibility and snapshot consistency. Validate
// its complete result without repairing it or inferring a grant from version.
func safeEffectivePermissions(r *userv1.GetEffectivePermissionsResponse, target uint64, application string) (domain.EffectivePermissions, error) {
	if r == nil || r.UserId != target || domain.ValidateUserDetailID(r.UserId) != nil || r.Version == 0 || r.Version > 9223372036854775807 {
		return domain.EffectivePermissions{}, common.ErrInternalServerError
	}
	switch r.UserStatus {
	case "ACTIVE", "PENDING", "SUSPENDED", "DEACTIVATED":
	default:
		return domain.EffectivePermissions{}, common.ErrInternalServerError
	}
	out := domain.EffectivePermissions{UserID: r.UserId, UserStatus: r.UserStatus, Version: strconv.FormatUint(r.Version, 10), Permissions: make([]domain.EffectivePermission, len(r.Permissions))}
	previous := ""
	for i, p := range r.Permissions {
		if p == nil || p.Code <= previous || strings.Contains(p.Code, "*") || len(p.Roles) == 0 {
			return domain.EffectivePermissions{}, common.ErrInternalServerError
		}
		namespace, suffix, ok := strings.Cut(p.Code, ".")
		if !ok || namespace == "" || suffix == "" || application != "" && namespace != application {
			return domain.EffectivePermissions{}, common.ErrInternalServerError
		}
		previous = p.Code
		item := domain.EffectivePermission{Code: p.Code, Roles: make([]domain.EffectivePermissionRole, len(p.Roles))}
		var previousID uint64
		for j, role := range p.Roles {
			if role == nil || domain.ValidateUserDetailID(role.RoleId) != nil || role.RoleId <= previousID || role.Code == "" {
				return domain.EffectivePermissions{}, common.ErrInternalServerError
			}
			previousID = role.RoleId
			item.Roles[j] = domain.EffectivePermissionRole{RoleID: role.RoleId, Code: role.Code}
		}
		out.Permissions[i] = item
	}
	return out, nil
}
