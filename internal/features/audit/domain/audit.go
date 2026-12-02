package domain

import (
	"context"
	"time"
)

const ReadPermission = "iam.audit.read"

type Actor struct {
	UserID             uint64
	MustChangePassword bool
	Permissions        map[string]bool
}

// Input retains all already URL-decoded values, including duplicate keys.
type Input map[string][]string

type Query struct {
	Page, Limit                                int32
	LastID                                     string
	ActorUserID                                *uint64
	ActorService, Action, TargetType, TargetID string
	OccurredFrom, OccurredBefore               *time.Time
}

type Page struct {
	Items      []Item `json:"items"`
	Total      int64  `json:"total"`
	Page       int32  `json:"page"`
	Limit      int32  `json:"limit"`
	TotalPages int32  `json:"total_pages"`
	HasNext    bool   `json:"has_next"`
	HasPrev    bool   `json:"has_prev"`
	NextCursor string `json:"next_cursor"`
}

type Item struct {
	ID           string    `json:"id"`
	ActorUserID  *uint64   `json:"actor_user_id"`
	ActorService *string   `json:"actor_service"`
	Action       string    `json:"action"`
	TargetType   string    `json:"target_type"`
	TargetID     string    `json:"target_id"`
	SafeBefore   *Snapshot `json:"safe_before"`
	SafeAfter    *Snapshot `json:"safe_after"`
	Reason       *string   `json:"reason"`
	RequestID    *string   `json:"request_id"`
	TraceID      *string   `json:"trace_id"`
	OccurredAt   string    `json:"occurred_at"`
}

// Snapshot projects available protobuf presence, not original raw JSON presence.
// Nil snapshots are null; a present default snapshot is {}. Scalar defaults and
// empty arrays are omitted. IDs/version use decimal strings without narrowing.
type Snapshot struct {
	Version         string   `json:"version,omitempty"`
	Status          string   `json:"status,omitempty"`
	Name            *string  `json:"name,omitempty"`
	Description     *string  `json:"description,omitempty"`
	Address         *string  `json:"address,omitempty"`
	Phone           *string  `json:"phone,omitempty"`
	CountryCode     *string  `json:"country_code,omitempty"`
	RoleIDs         []string `json:"role_ids,omitempty"`
	PermissionCodes []string `json:"permission_codes,omitempty"`
	ApplicationID   string   `json:"application_id,omitempty"`
	SessionID       string   `json:"session_id,omitempty"`
	ReasonCode      string   `json:"reason_code,omitempty"`
	NoOp            bool     `json:"no_op,omitempty"`
}

type ListAuditLogsGateway interface {
	ListAuditLogs(context.Context, Query) (Page, error)
}

// Clone makes the nested historical view independent of an injected gateway.
func (p Page) Clone() Page {
	items := make([]Item, len(p.Items))
	for i, item := range p.Items {
		item.ActorUserID = copyPointer(item.ActorUserID)
		item.ActorService = copyPointer(item.ActorService)
		item.Reason = copyPointer(item.Reason)
		item.RequestID = copyPointer(item.RequestID)
		item.TraceID = copyPointer(item.TraceID)
		item.SafeBefore = copySnapshot(item.SafeBefore)
		item.SafeAfter = copySnapshot(item.SafeAfter)
		items[i] = item
	}
	p.Items = items
	return p
}

func copySnapshot(s *Snapshot) *Snapshot {
	if s == nil {
		return nil
	}
	out := *s
	out.Name = copyPointer(s.Name)
	out.Description = copyPointer(s.Description)
	out.Address = copyPointer(s.Address)
	out.Phone = copyPointer(s.Phone)
	out.CountryCode = copyPointer(s.CountryCode)
	out.RoleIDs = append([]string(nil), s.RoleIDs...)
	out.PermissionCodes = append([]string(nil), s.PermissionCodes...)
	return &out
}
func copyPointer[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
