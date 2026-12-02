package authservice

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuditLogClient interface {
	ListAuditLogs(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error)
}
type Gateway struct{ client AuditLogClient }

func New(c AuditLogClient) (*Gateway, error) {
	if c == nil {
		return nil, dictionary.ErrAuditGatewayClientRequired
	}
	return &Gateway{client: c}, nil
}

func (g *Gateway) ListAuditLogs(ctx context.Context, input domain.Query) (domain.Page, error) {
	if ctx == nil {
		return domain.Page{}, dictionary.ErrAuditGatewayContextRequired
	}
	q, err := input.NormalizeAndValidate()
	if err != nil {
		return domain.Page{}, err
	}
	filter := &auditv1.AuditLogFilter{ActorUserId: copyPointer(q.ActorUserID), ActorService: q.ActorService, Action: q.Action, TargetType: q.TargetType, TargetId: q.TargetID}
	if q.OccurredFrom != nil {
		filter.OccurredFrom = timestamppb.New(*q.OccurredFrom)
	}
	if q.OccurredBefore != nil {
		filter.OccurredBefore = timestamppb.New(*q.OccurredBefore)
	}
	request := &auditv1.ListAuditLogsRequest{Query: &paginatorv1.PageQuery{Page: q.Page, Limit: q.Limit, LastId: q.LastID}, Filter: filter}
	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Delete("version")
	md.Delete("idempotency-key")
	result, err := g.client.ListAuditLogs(metadata.NewOutgoingContext(ctx, md), request)
	if err != nil {
		return domain.Page{}, err
	}
	return auditPage(result)
}

// The backend owns current authority, filtered totals, storage validation and
// cursor binding. Never repair, refetch or partially return a malformed page.
func auditPage(r *auditv1.ListAuditLogsResponse) (domain.Page, error) {
	if r == nil || r.Meta == nil {
		return domain.Page{}, common.ErrInternalServerError
	}
	m := r.Meta
	if m.Page < 1 || m.Limit < 1 || m.Limit > 100 || m.Total < 0 || m.TotalPages < 0 || len(r.Items) > int(m.Limit) || len(r.NextCursor) > 4096 || m.HasNext && r.NextCursor == "" || !m.HasNext && r.NextCursor != "" {
		return domain.Page{}, common.ErrInternalServerError
	}
	out := domain.Page{Items: make([]domain.Item, len(r.Items)), Total: m.Total, Page: m.Page, Limit: m.Limit, TotalPages: m.TotalPages, HasNext: m.HasNext, HasPrev: m.HasPrev, NextCursor: r.NextCursor}
	seen := make(map[uint64]bool, len(r.Items))
	var previousAt time.Time
	var previousID uint64
	for i, item := range r.Items {
		mapped, err := auditItem(item)
		if err != nil {
			return domain.Page{}, err
		}
		at := item.OccurredAt.AsTime()
		if seen[item.Id] || i > 0 && (at.After(previousAt) || at.Equal(previousAt) && item.Id >= previousID) {
			return domain.Page{}, common.ErrInternalServerError
		}
		seen[item.Id] = true
		previousAt, previousID = at, item.Id
		out.Items[i] = mapped
	}
	return out, nil
}

func auditItem(r *auditv1.AuditLogItem) (domain.Item, error) {
	if r == nil || r.Id == 0 || r.Id > 9223372036854775807 || r.ActorUserId == nil && r.ActorService == nil || r.OccurredAt == nil || r.OccurredAt.CheckValid() != nil {
		return domain.Item{}, common.ErrInternalServerError
	}
	if r.ActorUserId != nil && (*r.ActorUserId == 0 || *r.ActorUserId > 2147483647) {
		return domain.Item{}, common.ErrInternalServerError
	}
	at := r.OccurredAt.AsTime().UTC()
	if at.IsZero() {
		return domain.Item{}, common.ErrInternalServerError
	}
	for _, f := range []struct {
		value    *string
		max      int
		required bool
	}{{r.ActorService, 100, true}, {&r.Action, 100, true}, {&r.TargetType, 50, true}, {&r.TargetId, 100, true}, {r.Reason, 500, false}, {r.RequestId, 100, false}, {r.TraceId, 100, false}} {
		if f.value != nil && !historicalText(*f.value, f.max, f.required) {
			return domain.Item{}, common.ErrInternalServerError
		}
	}
	before, err := auditSnapshot(r.SafeBefore)
	if err != nil {
		return domain.Item{}, err
	}
	after, err := auditSnapshot(r.SafeAfter)
	if err != nil {
		return domain.Item{}, err
	}
	return domain.Item{ID: strconv.FormatUint(r.Id, 10), ActorUserID: copyPointer(r.ActorUserId), ActorService: copyPointer(r.ActorService), Action: r.Action, TargetType: r.TargetType, TargetID: r.TargetId, SafeBefore: before, SafeAfter: after, Reason: copyPointer(r.Reason), RequestID: copyPointer(r.RequestId), TraceID: copyPointer(r.TraceId), OccurredAt: at.Format(time.RFC3339Nano)}, nil
}

// Historical safe text has rune bounds but does not use new-input normalization
// or query control-character rules. JSON escaping preserves stored text safely.
func historicalText(s string, max int, required bool) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= max && (!required || strings.TrimSpace(s) != "")
}
func copyPointer[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
