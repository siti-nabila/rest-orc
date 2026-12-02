package domain

import "context"

const CreatePermission = "iam.role.create"

// Description presence remains part of the backend's idempotency intent.
type CreateRoleBody struct {
	ApplicationCode *string  `json:"application_code"`
	Code            *string  `json:"code"`
	Name            *string  `json:"name"`
	Description     *string  `json:"description"`
	PermissionCodes []string `json:"permission_codes"`
}

type CreateRoleRequest struct {
	Body           CreateRoleBody
	IdempotencyKey string
}

type CreateRoleGateway interface {
	CreateRole(context.Context, CreateRoleRequest) (Detail, error)
}
