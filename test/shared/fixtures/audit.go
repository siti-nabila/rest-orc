package fixtures

import (
	"time"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	paginatorv1 "github.com/siti-nabila/api-contracts/pb/paginator/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func AuditLogResponse() *auditv1.ListAuditLogsResponse {
	actor := uint64(17)
	service, request := "rest-orc", "audit-demo"
	at := time.Date(2026, 11, 10, 8, 9, 10, 123456000, time.UTC)
	return &auditv1.ListAuditLogsResponse{Items: []*auditv1.AuditLogItem{{Id: 9007199254740993, ActorUserId: &actor, ActorService: &service, Action: "USER_STATUS_CHANGED", TargetType: "USER", TargetId: "23", SafeAfter: &auditv1.AuditSnapshot{}, RequestId: &request, OccurredAt: timestamppb.New(at)}}, Meta: &paginatorv1.PageMeta{Page: 1, Limit: 20, Total: 1, TotalPages: 1}}
}

const AuditLogBody = `{"code":"SS","message":"Audit logs retrieved successfully.","data":{"items":[{"id":"9007199254740993","actor_user_id":17,"actor_service":"rest-orc","action":"USER_STATUS_CHANGED","target_type":"USER","target_id":"23","safe_before":null,"safe_after":{},"reason":null,"request_id":"audit-demo","trace_id":null,"occurred_at":"2026-11-10T08:09:10.123456Z"}],"total":1,"page":1,"limit":20,"total_pages":1,"has_next":false,"has_prev":false,"next_cursor":""}}`

func AuditSnapshot() *auditv1.AuditSnapshot {
	name, description, address, phone, country := " Legacy\nName ", "", "Old\tAddress", "legacy-phone", ""
	return &auditv1.AuditSnapshot{Version: 9007199254740993, Status: "OLD_STATE", Name: &name, Description: &description, Address: &address, Phone: &phone, CountryCode: &country, RoleIds: []uint64{18446744073709551615, 2, 2}, PermissionCodes: []string{" legacy code ", "legacy code", "legacy code"}, ApplicationId: 18446744073709551615, SessionId: "abcdefab-abcd-abcd-abcd-abcdefabcdef", ReasonCode: "OLD_REASON_1", NoOp: true}
}

// Each mutation starts from an independently allocated valid page. Used by
// gateway/HTTP/TLS suites to require whole-result failure on malformed success.
func InvalidAuditCases() map[string]func(*auditv1.ListAuditLogsResponse) {
	return map[string]func(*auditv1.ListAuditLogsResponse){
		"nil metadata":           func(r *auditv1.ListAuditLogsResponse) { r.Meta = nil },
		"nil item":               func(r *auditv1.ListAuditLogsResponse) { r.Items[0] = nil },
		"zero id":                func(r *auditv1.ListAuditLogsResponse) { r.Items[0].Id = 0 },
		"overflow id":            func(r *auditv1.ListAuditLogsResponse) { r.Items[0].Id = 9223372036854775808 },
		"no actor":               func(r *auditv1.ListAuditLogsResponse) { r.Items[0].ActorUserId = nil; r.Items[0].ActorService = nil },
		"zero actor":             func(r *auditv1.ListAuditLogsResponse) { x := uint64(0); r.Items[0].ActorUserId = &x },
		"overflow actor":         func(r *auditv1.ListAuditLogsResponse) { x := uint64(2147483648); r.Items[0].ActorUserId = &x },
		"empty service":          func(r *auditv1.ListAuditLogsResponse) { s := " "; r.Items[0].ActorService = &s },
		"empty action":           func(r *auditv1.ListAuditLogsResponse) { r.Items[0].Action = "" },
		"empty target type":      func(r *auditv1.ListAuditLogsResponse) { r.Items[0].TargetType = "" },
		"empty target id":        func(r *auditv1.ListAuditLogsResponse) { r.Items[0].TargetId = "" },
		"invalid UTF8":           func(r *auditv1.ListAuditLogsResponse) { r.Items[0].Action = string([]byte{255}) },
		"missing timestamp":      func(r *auditv1.ListAuditLogsResponse) { r.Items[0].OccurredAt = nil },
		"invalid timestamp":      func(r *auditv1.ListAuditLogsResponse) { r.Items[0].OccurredAt = &timestamppb.Timestamp{Nanos: -1} },
		"zero timestamp":         func(r *auditv1.ListAuditLogsResponse) { r.Items[0].OccurredAt = timestamppb.New(time.Time{}) },
		"negative total":         func(r *auditv1.ListAuditLogsResponse) { r.Meta.Total = -1 },
		"negative pages":         func(r *auditv1.ListAuditLogsResponse) { r.Meta.TotalPages = -1 },
		"zero page":              func(r *auditv1.ListAuditLogsResponse) { r.Meta.Page = 0 },
		"zero limit":             func(r *auditv1.ListAuditLogsResponse) { r.Meta.Limit = 0 },
		"overflow limit":         func(r *auditv1.ListAuditLogsResponse) { r.Meta.Limit = 101 },
		"missing next cursor":    func(r *auditv1.ListAuditLogsResponse) { r.Meta.HasNext = true },
		"unexpected next cursor": func(r *auditv1.ListAuditLogsResponse) { r.NextCursor = "opaque" },
		"duplicate id": func(r *auditv1.ListAuditLogsResponse) {
			second := proto.Clone(r.Items[0]).(*auditv1.AuditLogItem)
			r.Items = append(r.Items, second)
		},
		"unsorted time": func(r *auditv1.ListAuditLogsResponse) {
			second := proto.Clone(r.Items[0]).(*auditv1.AuditLogItem)
			second.Id--
			second.OccurredAt = timestamppb.New(r.Items[0].OccurredAt.AsTime().Add(time.Nanosecond))
			r.Items = append(r.Items, second)
		},
		"unsorted id tie": func(r *auditv1.ListAuditLogsResponse) {
			second := proto.Clone(r.Items[0]).(*auditv1.AuditLogItem)
			second.Id++
			r.Items = append(r.Items, second)
		},
		"negative snapshot version": func(r *auditv1.ListAuditLogsResponse) { r.Items[0].SafeAfter.Version = -1 },
		"zero snapshot role":        func(r *auditv1.ListAuditLogsResponse) { r.Items[0].SafeAfter.RoleIds = []uint64{0} },
		"invalid snapshot session":  func(r *auditv1.ListAuditLogsResponse) { r.Items[0].SafeAfter.SessionId = "SESSION" },
		"invalid snapshot reason":   func(r *auditv1.ListAuditLogsResponse) { r.Items[0].SafeAfter.ReasonCode = "lowercase" },
		"empty snapshot permission": func(r *auditv1.ListAuditLogsResponse) { r.Items[0].SafeAfter.PermissionCodes = []string{" "} },
	}
}
