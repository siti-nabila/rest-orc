package domain

import "context"

const UpdatePermission = "iam.role.update"

// Nil means unchanged; a selected empty description requests clearing its value.
type UpdateRoleBody struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type UpdateRoleRequest struct {
	RoleID         uint64
	Version        uint64
	IdempotencyKey *string
	Body           UpdateRoleBody
}

type UpdateRoleResponse struct {
	Role    Role `json:"role"`
	Changed bool `json:"changed"`
}

type UpdateRoleGateway interface {
	UpdateRole(context.Context, UpdateRoleRequest) (UpdateRoleResponse, error)
}
