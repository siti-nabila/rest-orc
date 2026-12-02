package test_scenarios

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/authorization/domain"
	gateway "github.com/siti-nabila/rest-orc/internal/features/authorization/gateway/authservice"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type client func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error)

func (f client) EvaluateAccess(c context.Context, r *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
	return f(c, r)
}
func All() []testutils.Scenario {
	return []testutils.Scenario{{Name: "minimal payload metadata ownership and complete precise decisions", Run: mapping}, {Name: "malformed whole-result and original dependency failures", Run: malformed}, {Name: "distinct concurrent selections self and scalar result ownership", Run: concurrent}}
}
func mapping(t *testing.T) {
	if _, e := gateway.New(nil); e == nil {
		t.Fatal("nil client")
	}
	md := metadata.Pairs("authorization", "Bearer original", "x-request-id", "evaluation", "version", "88", "idempotency-key", "ignored")
	ctx, cancel := context.WithCancel(metadata.NewOutgoingContext(context.Background(), md))
	defer cancel()
	q := domain.Query{ApplicationCode: " clm ", PermissionCode: " clm.document.status.update "}
	calls := 0
	r := fixtures.AccessDecisionResponse(17)
	// Unknown generated fields must not escape explicit projection.
	r.ProtoReflect().SetUnknown(protowire.AppendString(protowire.AppendTag(nil, 100, protowire.BytesType), "private-sentinel"))
	g, _ := gateway.New(client(func(c context.Context, req *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
		calls++
		actual, _ := metadata.FromOutgoingContext(c)
		want := md.Copy()
		want.Delete("version")
		want.Delete("idempotency-key")
		if !reflect.DeepEqual(actual, want) || c.Done() != ctx.Done() {
			t.Error(actual)
		}
		actual.Set("x-request-id", "dependency-mutation")
		if req.ApplicationCode != "clm" || req.PermissionCode != "clm.document.status.update" {
			t.Error(req)
		}
		req.ApplicationCode = "iam"
		req.PermissionCode = "iam.user.read"
		return r, nil
	}))
	for _, bad := range []struct {
		c    context.Context
		self uint64
		q    domain.Query
	}{{nil, 17, q}, {ctx, 0, q}, {ctx, 2147483648, q}, {ctx, 17, domain.Query{}}, {ctx, 17, domain.Query{ApplicationCode: "clm", PermissionCode: "iam.user.read"}}} {
		if _, e := g.EvaluateAccess(bad.c, bad.self, bad.q); e == nil {
			t.Fatal("guard")
		}
	}
	if calls != 0 {
		t.Fatal(calls)
	}
	out, e := g.EvaluateAccess(ctx, 17, q)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(out)
	var body struct{ Data json.RawMessage }
	_ = json.Unmarshal([]byte(fixtures.AccessDecisionBody), &body)
	if string(b) != string(body.Data) {
		t.Fatal(string(b))
	}
	if q.ApplicationCode != " clm " || q.PermissionCode != " clm.document.status.update " || md.Get("x-request-id")[0] != "evaluation" || md.Get("version")[0] != "88" {
		t.Fatal("mutated parent/input")
	}
	r.Sid = "00000000-0000-0000-0000-000000000017"
	r.EvaluatedAt.Nanos = 1
	r.UserVersion = 1
	if out.SID == r.Sid || out.EvaluatedAt == r.EvaluatedAt.AsTime().Format(time.RFC3339Nano) || out.UserVersion == "1" {
		t.Fatal("aliased result")
	}
	for reason := int32(1); reason <= 4; reason++ {
		r = fixtures.AccessDecisionResponse(17)
		r.Reason = authorizationv1.AccessDecisionReason(reason)
		r.Allowed = reason == 1
		out, e = g.EvaluateAccess(ctx, 17, q)
		if e != nil || out.Allowed != (reason == 1) {
			t.Fatal(out, e)
		}
		old := out
		r.Allowed = !r.Allowed
		if old != out {
			t.Fatal("mutated prior")
		}
	}
	for _, version := range []uint64{1, 9007199254740993, 9223372036854775807} {
		r = fixtures.AccessDecisionResponse(17)
		r.UserVersion = version
		out, e = g.EvaluateAccess(ctx, 17, q)
		if e != nil || out.UserVersion != strconv.FormatUint(version, 10) {
			t.Fatal(out, e)
		}
	}
	for _, at := range []time.Time{time.Date(1, 1, 1, 0, 0, 0, 1, time.UTC), time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC)} {
		r = fixtures.AccessDecisionResponse(17)
		r.EvaluatedAt = timestamppb.New(at)
		out, e = g.EvaluateAccess(ctx, 17, q)
		if e != nil || out.EvaluatedAt != at.Format(time.RFC3339Nano) {
			t.Fatal(out, e)
		}
	}
	r = fixtures.AccessDecisionResponse(17)
	for _, reason := range []int32{1, 2, 1, 4} {
		r.Reason = authorizationv1.AccessDecisionReason(reason)
		r.Allowed = reason == 1
		out, e = g.EvaluateAccess(ctx, 17, q)
		if e != nil || out.UserVersion != "9007199254740993" || out.Allowed != r.Allowed {
			t.Fatal(out, e)
		}
	}
}
func malformed(t *testing.T) {
	for name, change := range fixtures.InvalidAccessDecisionCases() {
		t.Run(name, func(t *testing.T) {
			calls := 0
			r := fixtures.AccessDecisionResponse(17)
			change(r)
			g, _ := gateway.New(client(func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
				calls++
				return r, nil
			}))
			out, e := g.EvaluateAccess(context.Background(), 17, domain.Query{ApplicationCode: "clm", PermissionCode: "clm.doc.read"})
			if !errors.Is(e, common.ErrInternalServerError) || out != (domain.Decision{}) || calls != 1 {
				t.Fatal(out, e, calls)
			}
		})
	}
	var failure error
	r := (*authorizationv1.EvaluateAccessResponse)(nil)
	g, _ := gateway.New(client(func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
		return r, failure
	}))
	q := domain.Query{ApplicationCode: "clm", PermissionCode: "clm.doc.read"}
	if _, e := g.EvaluateAccess(context.Background(), 17, q); !errors.Is(e, common.ErrInternalServerError) {
		t.Fatal(e)
	}
	for _, message := range []string{"private dependency", "finalization", "namespace", "quota"} {
		failure = errors.New(message)
		if _, e := g.EvaluateAccess(context.Background(), 17, q); e != failure {
			t.Fatal(e)
		}
	}
}
func concurrent(t *testing.T) {
	const n = 16
	arrived := make(chan struct{}, n)
	release := make(chan struct{})
	var wg sync.WaitGroup
	g, _ := gateway.New(client(func(c context.Context, r *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
		md, _ := metadata.FromOutgoingContext(c)
		id, _ := strconv.ParseUint(md.Get("x-request-id")[0], 10, 64)
		text := strconv.FormatUint(id, 10)
		arrived <- struct{}{}
		<-release
		if r.ApplicationCode != "app_"+text || r.PermissionCode != "app_"+text+".doc.read" {
			t.Error(r)
		}
		out := fixtures.AccessDecisionResponse(id)
		out.Sid = fmt.Sprintf("abcdefab-abcd-abcd-abcd-%012x", id)
		out.UserVersion += id
		out.EvaluatedAt.Nanos = int32(id)
		if id%2 == 0 {
			out.Allowed = true
			out.Reason = 1
		}
		return out, nil
	}))
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(id uint64) {
			defer wg.Done()
			text := strconv.FormatUint(id, 10)
			ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-request-id", text))
			out, e := g.EvaluateAccess(ctx, id, domain.Query{ApplicationCode: "app_" + text, PermissionCode: "app_" + text + ".doc.read"})
			if e != nil || out.UserID != id || out.Allowed != (id%2 == 0) || out.UserVersion != strconv.FormatUint(9007199254740993+id, 10) || out.SID != fmt.Sprintf("abcdefab-abcd-abcd-abcd-%012x", id) {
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
