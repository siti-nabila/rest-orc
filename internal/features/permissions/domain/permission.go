package domain

import "context"

const ReadPermission = "iam.permission.read"

type PermissionActor struct {
	UserID             uint64
	MustChangePassword bool
	Permissions        map[string]bool
}
type PermissionListInput map[string][]string
type PermissionListQuery struct {
	Page, Limit     int32
	Keyword, LastID string
	ApplicationCode string
}

// PermissionPage preserves the backend int64 total for both representations.
type PermissionPage[T any] struct {
	Items      []T    `json:"items"`
	Total      int64  `json:"total"`
	Page       int32  `json:"page"`
	Limit      int32  `json:"limit"`
	TotalPages int32  `json:"total_pages"`
	HasNext    bool   `json:"has_next"`
	HasPrev    bool   `json:"has_prev"`
	NextCursor string `json:"next_cursor"`
}
type Permission struct {
	ID              uint64 `json:"id"`
	ApplicationID   uint64 `json:"application_id"`
	ApplicationCode string `json:"application_code"`
	Code            string `json:"code"`
	Description     string `json:"description"`
}
type PermissionOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}
type PermissionListGateway interface {
	ListPermissions(context.Context, PermissionListQuery) (PermissionPage[Permission], error)
}
