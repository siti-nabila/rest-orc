package test_scenarios

import (
	"context"
	"reflect"
	"testing"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	gw "github.com/siti-nabila/rest-orc/internal/features/roles/gateway/authservice"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

type roleStatusClient func(context.Context, *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error)

func (f roleStatusClient) ChangeRoleStatus(c context.Context, r *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
	return f(c, r)
}
func RoleStatusScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "status exact payload copied metadata original response and pointer isolation", Run: statusMapping}, {Name: "status malformed success and direct guards never retry", Run: statusMalformed}}
}
func statusMapping(t *testing.T) {
	if _, err := gw.NewRoleStatus(nil); err == nil {
		t.Fatal("nil client")
	}
	for _, mode := range []string{"disabled no-op", "active changed", "original replay", "max values"} {
		t.Run(mode, func(t *testing.T) {
			r := shared.RoleStatusRequest()
			state := "DISABLED"
			if mode == "active changed" {
				state = "ACTIVE"
			}
			r.Status = &state
			if mode == "max values" {
				r.RoleID = 2147483647
				r.Version = 9223372036854775807
			}
			want := &rolev1.ChangeRoleStatusRequest{RoleId: r.RoleID, Status: proto.String(state), Reason: "暂停审核员", ExpectedRoleVersion: proto.Uint64(r.Version)}
			result := shared.RoleStatusResult(want)
			if mode == "active changed" {
				result.Changed = true
			}
			if mode == "original replay" {
				result.Version = 2
			}
			md := metadata.Pairs("authorization", "Bearer owner", "x-request-id", "status", "version", "old", "idempotency-key", "old", "idempotency-key", "old2")
			ctx := metadata.NewOutgoingContext(context.Background(), md)
			calls := 0
			g, _ := gw.NewRoleStatus(roleStatusClient(func(c context.Context, p *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
				calls++
				actual, _ := metadata.FromOutgoingContext(c)
				expected := md.Copy()
				expected.Delete("version")
				expected.Set("idempotency-key", r.IdempotencyKey)
				if !proto.Equal(p, want) || !reflect.DeepEqual(actual, expected) {
					t.Fatal(p, want, actual)
				}
				p.RoleId = 99
				*p.Status = "mutated"
				*p.ExpectedRoleVersion = 1
				p.Reason = "mutated"
				actual.Set("authorization", "changed")
				return result, nil
			}))
			out, err := g.ChangeRoleStatus(ctx, r)
			if err != nil || calls != 1 || out.RoleID != r.RoleID || out.Status != state || out.Changed != result.Changed || mode == "original replay" && out.Version != "2" {
				t.Fatal(out, err, calls)
			}
			if *r.Status != state || *r.Reason != " 暂停审核员 \t " || md.Get("authorization")[0] != "Bearer owner" || len(md.Get("idempotency-key")) != 2 {
				t.Fatal("parent/input alias")
			}
			out.Status = "changed"
			if result.Status != state {
				t.Fatal("response alias")
			}
		})
	}
}
func statusMalformed(t *testing.T) {
	r := shared.RoleStatusRequest()
	for _, mode := range []string{"nil", "zero ID", "large ID", "wrong ID", "invalid status", "wrong status", "zero version", "overflow version"} {
		t.Run(mode, func(t *testing.T) {
			out := &rolev1.ChangeRoleStatusResponse{RoleId: 10, Status: "DISABLED", Version: r.Version}
			switch mode {
			case "nil":
				out = nil
			case "zero ID":
				out.RoleId = 0
			case "large ID":
				out.RoleId = 2147483648
			case "wrong ID":
				out.RoleId = 11
			case "invalid status":
				out.Status = "UNKNOWN"
			case "wrong status":
				out.Status = "ACTIVE"
			case "zero version":
				out.Version = 0
			case "overflow version":
				out.Version = 1 << 63
			}
			calls := 0
			g, _ := gw.NewRoleStatus(roleStatusClient(func(context.Context, *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
				calls++
				return out, nil
			}))
			got, err := g.ChangeRoleStatus(context.Background(), r)
			if err != common.ErrInternalServerError || calls != 1 || got.RoleID != 0 {
				t.Fatal(got, err, calls)
			}
		})
	}
	calls := 0
	g, _ := gw.NewRoleStatus(roleStatusClient(func(context.Context, *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
		calls++
		return nil, context.Canceled
	}))
	if _, err := g.ChangeRoleStatus(nil, r); err == nil || calls != 0 {
		t.Fatal(err)
	}
	for _, bad := range []domain.ChangeRoleStatusRequest{{}, {RoleID: 10, Version: 1, IdempotencyKey: "k"}, {RoleID: 10, Version: 1, IdempotencyKey: "k", Status: proto.String("ACTIVE"), Reason: proto.String("ab")}} {
		if _, err := g.ChangeRoleStatus(context.Background(), bad); err == nil || calls != 0 {
			t.Fatal(err)
		}
	}
	if _, err := g.ChangeRoleStatus(context.Background(), r); err != context.Canceled || calls != 1 {
		t.Fatal(err, calls)
	}
}
