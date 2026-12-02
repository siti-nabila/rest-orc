package domain

import "context"

const PermissionUpdatePermission = "iam.role.permission.update"

// A nonnil set is required intent. Empty codes explicitly clear every mapping.
type PermissionSet struct {
	Codes []string `json:"codes"`
}

type ReplaceRolePermissionsBody struct {
	Permissions *PermissionSet `json:"permissions"`
	Reason      *string        `json:"reason"`
}

type ReplaceRolePermissionsRequest struct {
	RoleID         uint64
	Permissions    *PermissionSet
	Reason         *string
	Version        uint64
	IdempotencyKey string
}

type ReplaceRolePermissionsResponse struct {
	Role        Role         `json:"role"`
	Permissions []Permission `json:"permissions"`
	Changed     bool         `json:"changed"`
}

type ReplaceRolePermissionsGateway interface {
	ReplaceRolePermissions(context.Context, ReplaceRolePermissionsRequest) (ReplaceRolePermissionsResponse, error)
}
