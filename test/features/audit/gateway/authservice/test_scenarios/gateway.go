package test_scenarios

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/audit/domain"
	gateway "github.com/siti-nabila/rest-orc/internal/features/audit/gateway/authservice"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

type client func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error)

func (f client) ListAuditLogs(c context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
	return f(c, r)
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "application cursor ceiling without HTTP transport assumptions", Run: cursorBound}, {Name: "minimal payload guards and historical page", Run: payload}, {Name: "complete malformed page rejection", Run: malformed}, {Name: "sparse snapshot bounds and ownership", Run: snapshots}, {Name: "concurrent independent selections and fresh pages", Run: concurrent}}
}
func pointer[T any](v T) *T { return &v }

func payload(t *testing.T) {
	if _, e := gateway.New(nil); e == nil {
		t.Fatal("nil client")
	}
	md := metadata.Pairs("authorization", "Bearer original", "x-request-id", "audit", "version", "7", "idempotency-key", "ignored")
	ctx, cancel := context.WithCancel(metadata.NewOutgoingContext(context.Background(), md))
	defer cancel()
	from, _ := time.Parse(time.RFC3339Nano, "2026-11-10T15:00:00.123456789+07:00")
	before := from.Add(time.Nanosecond)
	q := domain.Query{Page: 3, Limit: 7, LastID: " %25+/opaque ", ActorUserID: pointer(uint64(17)), ActorService: " Service ", Action: " UNKNOWN_* ", TargetType: " USER ", TargetID: " deleted-23 ", OccurredFrom: &from, OccurredBefore: &before}
	calls := 0
	result := fixtures.AuditLogResponse()
	var failure error
	g, _ := gateway.New(client(func(c context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		calls++
		actual, _ := metadata.FromOutgoingContext(c)
		want := md.Copy()
		want.Delete("version")
		want.Delete("idempotency-key")
		if !reflect.DeepEqual(actual, want) || c.Done() != ctx.Done() {
			t.Fatal(actual)
		}
		actual.Set("x-request-id", "changed")
		b, _ := json.Marshal(r.Query)
		if string(b) != `{"page":3,"limit":7,"last_id":" %25+/opaque "}` {
			t.Fatal(string(b))
		}
		f := r.Filter
		if f.ActorUserId == q.ActorUserID || f.GetActorUserId() != 17 || f.ActorService != "Service" || f.Action != "UNKNOWN_*" || f.TargetType != "USER" || f.TargetId != "deleted-23" || !f.OccurredFrom.AsTime().Equal(from) || f.OccurredFrom.Nanos != 123456789 || !f.OccurredBefore.AsTime().Equal(before) {
			t.Fatal(r)
		}
		*f.ActorUserId = 99
		f.OccurredFrom.Nanos = 0
		return result, failure
	}))
	for _, bad := range []struct {
		c context.Context
		q domain.Query
	}{{nil, q}, {ctx, domain.Query{Page: -1}}, {ctx, domain.Query{Limit: 101}}, {ctx, domain.Query{ActorUserID: pointer(uint64(0))}}, {ctx, domain.Query{TargetID: "23"}}} {
		if _, e := g.ListAuditLogs(bad.c, bad.q); e == nil {
			t.Fatal("guard accepted")
		}
	}
	if calls != 0 {
		t.Fatal(calls)
	}
	out, e := g.ListAuditLogs(ctx, q)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(out)
	var body struct{ Data json.RawMessage }
	_ = json.Unmarshal([]byte(fixtures.AuditLogBody), &body)
	if string(b) != string(body.Data) {
		t.Fatal(string(b))
	}
	if *q.ActorUserID != 17 || q.ActorService != " Service " || from.Nanosecond() != 123456789 || md.Get("x-request-id")[0] != "audit" || md.Get("version")[0] != "7" {
		t.Fatal("mutated input")
	}
	for _, id := range []uint64{1, 9007199254740993, math.MaxInt64} {
		result = fixtures.AuditLogResponse()
		result.Items[0].Id = id
		result.Items[0].Reason = pointer("")
		result.Items[0].TraceId = pointer("")
		out, e = g.ListAuditLogs(ctx, q)
		if e != nil || out.Items[0].ID != strconv.FormatUint(id, 10) || out.Items[0].Reason == nil || *out.Items[0].Reason != "" {
			t.Fatal(out, e)
		}
	}
	for _, actor := range []string{"user", "service", "both"} {
		result = fixtures.AuditLogResponse()
		if actor == "user" {
			result.Items[0].ActorService = nil
		}
		if actor == "service" {
			result.Items[0].ActorUserId = nil
		}
		result.Items[0].Action = " Legacy\nAction "
		out, e = g.ListAuditLogs(ctx, q)
		if e != nil || out.Items[0].Action != " Legacy\nAction " {
			t.Fatal(out, e)
		}
	}
	result = fixtures.AuditLogResponse()
	result.Items = nil
	result.Meta.Total = math.MaxInt64
	result.Meta.Page = math.MaxInt32
	result.Meta.HasPrev = true
	out, e = g.ListAuditLogs(ctx, q)
	if e != nil || out.Items == nil || out.Total != math.MaxInt64 || out.Page != math.MaxInt32 || !out.HasPrev {
		t.Fatal(out, e)
	}
	failure = errors.New("cursor storage finalization")
	if _, e = g.ListAuditLogs(ctx, q); e != failure {
		t.Fatal(e)
	}
}
func malformed(t *testing.T) {
	cases := fixtures.InvalidAuditCases()
	cases["oversized cursor"] = func(r *auditv1.ListAuditLogsResponse) {
		r.Meta.HasNext = true
		r.NextCursor = strings.Repeat("x", 4097)
	}
	cases["excess item count"] = func(r *auditv1.ListAuditLogsResponse) {
		r.Meta.Limit = 1
		r.Items = append(r.Items, proto.Clone(r.Items[0]).(*auditv1.AuditLogItem))
	}
	for _, field := range []string{"service", "action", "target_type", "target_id", "reason", "request", "trace"} {
		field := field
		cases["text bound "+field] = func(r *auditv1.ListAuditLogsResponse) {
			s := strings.Repeat("界", 501)
			i := r.Items[0]
			switch field {
			case "service":
				i.ActorService = &s
			case "action":
				i.Action = s
			case "target_type":
				i.TargetType = s
			case "target_id":
				i.TargetId = s
			case "reason":
				i.Reason = &s
			case "request":
				i.RequestId = &s
			case "trace":
				i.TraceId = &s
			}
		}
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			r := fixtures.AuditLogResponse()
			change(r)
			calls := 0
			g, _ := gateway.New(client(func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
				calls++
				return r, nil
			}))
			out, e := g.ListAuditLogs(context.Background(), domain.Query{})
			if !errors.Is(e, common.ErrInternalServerError) || len(out.Items) != 0 || calls != 1 {
				t.Fatal(out, e, calls)
			}
		})
	}
	g, _ := gateway.New(client(func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		return nil, nil
	}))
	if _, e := g.ListAuditLogs(context.Background(), domain.Query{}); !errors.Is(e, common.ErrInternalServerError) {
		t.Fatal(e)
	}
}
func snapshots(t *testing.T) {
	r := fixtures.AuditLogResponse()
	s := fixtures.AuditSnapshot()
	r.Items[0].SafeBefore = s
	r.Items[0].SafeAfter = s
	g, _ := gateway.New(client(func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		return r, nil
	}))
	out, e := g.ListAuditLogs(context.Background(), domain.Query{})
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(out.Items[0].SafeAfter)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	if len(m) != 13 || m["version"] != "9007199254740993" || m["application_id"] != "18446744073709551615" || m["country_code"] != "" || m["no_op"] != true {
		t.Fatal(string(b))
	}
	a := out.Items[0].SafeBefore
	z := out.Items[0].SafeAfter
	for _, pair := range [][2]*string{{a.Name, z.Name}, {a.Description, z.Description}, {a.Address, z.Address}, {a.Phone, z.Phone}, {a.CountryCode, z.CountryCode}} {
		old := *pair[1]
		*pair[0] = "changed"
		if *pair[1] != old {
			t.Fatal("shared before/after")
		}
	}
	a.RoleIDs[0] = "2"
	a.PermissionCodes[0] = "changed"
	*out.Items[0].ActorUserID = 99
	*out.Items[0].ActorService = "changed"
	*out.Items[0].RequestID = "changed"
	if s.RoleIds[0] != math.MaxUint64 || s.PermissionCodes[0] != " legacy code " || *s.Name != " Legacy\nName " || *r.Items[0].ActorUserId != 17 || *r.Items[0].ActorService != "rest-orc" || *r.Items[0].RequestId != "audit-demo" || z.RoleIDs[0] != "18446744073709551615" || z.PermissionCodes[0] != " legacy code " {
		t.Fatal("aliased response")
	}
	for name, mutate := range map[string]func(*auditv1.AuditSnapshot){"status": func(s *auditv1.AuditSnapshot) { s.Status = strings.Repeat("界", 17) }, "name": func(s *auditv1.AuditSnapshot) { s.Name = pointer(strings.Repeat("界", 101)) }, "description": func(s *auditv1.AuditSnapshot) { s.Description = pointer(strings.Repeat("界", 101)) }, "address": func(s *auditv1.AuditSnapshot) { s.Address = pointer(strings.Repeat("界", 251)) }, "phone": func(s *auditv1.AuditSnapshot) { s.Phone = pointer(strings.Repeat("界", 21)) }, "country": func(s *auditv1.AuditSnapshot) { s.CountryCode = pointer(strings.Repeat("界", 5)) }, "permission": func(s *auditv1.AuditSnapshot) { s.PermissionCodes = []string{strings.Repeat("界", 151)} }, "invalid utf8": func(s *auditv1.AuditSnapshot) { s.Name = pointer(string([]byte{255})) }, "uppercase uuid": func(s *auditv1.AuditSnapshot) { s.SessionId = "ABCDEFAB-abcd-abcd-abcd-abcdefabcdef" }, "reason bound": func(s *auditv1.AuditSnapshot) { s.ReasonCode = strings.Repeat("A", 101) }} {
		t.Run(name, func(t *testing.T) {
			r.Items[0].SafeAfter = fixtures.AuditSnapshot()
			mutate(r.Items[0].SafeAfter)
			if _, e := g.ListAuditLogs(context.Background(), domain.Query{}); !errors.Is(e, common.ErrInternalServerError) {
				t.Fatal(e)
			}
		})
	}
	r = fixtures.AuditLogResponse()
	r.Items[0].SafeBefore = nil
	r.Items[0].SafeAfter = &auditv1.AuditSnapshot{}
	out, e = g.ListAuditLogs(context.Background(), domain.Query{})
	b, _ = json.Marshal(out.Items[0].SafeAfter)
	if e != nil || out.Items[0].SafeBefore != nil || string(b) != "{}" {
		t.Fatal(out, e, string(b))
	}
}
func concurrent(t *testing.T) {
	const n = 16
	arrived := make(chan struct{}, n)
	release := make(chan struct{})
	var wg sync.WaitGroup
	g, _ := gateway.New(client(func(c context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		arrived <- struct{}{}
		<-release
		id := r.Filter.GetActorUserId()
		text := strconv.FormatUint(id, 10)
		md, _ := metadata.FromOutgoingContext(c)
		if md.Get("x-request-id")[0] != text || r.Query.LastId != "cursor"+text || r.Filter.Action != "action"+text || r.Filter.OccurredFrom.Nanos != int32(id) {
			t.Error("crossed payload", r, md)
		}
		out := fixtures.AuditLogResponse()
		out.Items[0].ActorUserId = pointer(id)
		out.Items[0].SafeAfter = fixtures.AuditSnapshot()
		out.Items[0].SafeAfter.Name = pointer(text)
		if id%2 == 0 {
			out.Items[0].SafeBefore = &auditv1.AuditSnapshot{}
		}
		return out, nil
	}))
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(id uint64) {
			defer wg.Done()
			text := strconv.FormatUint(id, 10)
			at := time.Date(2026, 11, 10, 0, 0, 0, int(id), time.UTC)
			ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-request-id", text))
			out, e := g.ListAuditLogs(ctx, domain.Query{ActorUserID: &id, Action: "action" + text, LastID: "cursor" + text, OccurredFrom: &at})
			if e != nil || *out.Items[0].ActorUserID != id || *out.Items[0].SafeAfter.Name != text {
				t.Error(out, e)
			}
		}(uint64(i))
	}
	for i := 0; i < n; i++ {
		<-arrived
	}
	close(release)
	wg.Wait()
}

func cursorBound(t *testing.T) {
	calls := 0
	g, _ := gateway.New(client(func(_ context.Context, r *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		calls++
		if r.Query.LastId != strings.Repeat("%", 4096) {
			t.Error("cursor changed")
		}
		return fixtures.AuditLogResponse(), nil
	}))
	if _, e := g.ListAuditLogs(context.Background(), domain.Query{LastID: strings.Repeat("%", 4096)}); e != nil || calls != 1 {
		t.Fatal(e, calls)
	}
	if _, e := g.ListAuditLogs(context.Background(), domain.Query{LastID: strings.Repeat("%", 4097)}); e == nil || calls != 1 {
		t.Fatal(e, calls)
	}
}
