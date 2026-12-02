package domain

import "context"

type ChangeRoleStatusBody struct {
	Status *string `json:"status"`
	Reason *string `json:"reason"`
}

type ChangeRoleStatusRequest struct {
	RoleID         uint64
	Status         *string
	Reason         *string
	Version        uint64
	IdempotencyKey string
}

type ChangeRoleStatusResponse struct {
	RoleID  uint64 `json:"role_id"`
	Status  string `json:"status"`
	Version string `json:"version"`
	Changed bool   `json:"changed"`
}

type ChangeRoleStatusGateway interface {
	ChangeRoleStatus(context.Context, ChangeRoleStatusRequest) (ChangeRoleStatusResponse, error)
}
