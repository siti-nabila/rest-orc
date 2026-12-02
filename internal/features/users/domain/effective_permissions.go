package domain

import "context"

type EffectivePermissionsActor struct {
	UserID             uint64
	MustChangePassword bool
	Permissions        map[string]bool
}

// EffectivePermissionsInput retains repeated, already URL-decoded query values.
type EffectivePermissionsInput map[string][]string

type EffectivePermissionsQuery struct{ ApplicationCode string }

type UserEffectivePermissionsRequest struct {
	UserID string
	Input  EffectivePermissionsInput
}

// EffectivePermissions is descriptive, including retained contributions for
// inactive targets. Version is an entity version, never a permission cache key.
type EffectivePermissions struct {
	UserID      uint64                `json:"user_id"`
	UserStatus  string                `json:"user_status"`
	Version     string                `json:"version"`
	Permissions []EffectivePermission `json:"permissions"`
}

type EffectivePermission struct {
	Code  string                    `json:"code"`
	Roles []EffectivePermissionRole `json:"roles"`
}

type EffectivePermissionRole struct {
	RoleID uint64 `json:"role_id"`
	Code   string `json:"code"`
}

type GetMyEffectivePermissionsGateway interface {
	GetMyEffectivePermissions(context.Context, uint64, EffectivePermissionsQuery) (EffectivePermissions, error)
}

type GetUserEffectivePermissionsGateway interface {
	GetUserEffectivePermissions(context.Context, uint64, EffectivePermissionsQuery) (EffectivePermissions, error)
}
