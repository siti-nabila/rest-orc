package test_scenarios

import (
	"context"
	"encoding/json"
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
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type roleUpdater func(context.Context, *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error)

func (f roleUpdater) UpdateRole(c context.Context, r *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
	return f(c, r)
}
func RoleUpdateScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "update exact mask pointers metadata and original safe result", Run: updateMapping}, {Name: "update guards errors and malformed success no repair", Run: updateMalformed}}
}

func updateMapping(t *testing.T) {
	if _, err := gw.NewRoleUpdate(nil); err == nil {
		t.Fatal("nil client")
	}
	for _, mode := range []string{"both", "name only", "description only", "no key", "max values", "false historical", "null metadata"} {
		t.Run(mode, func(t *testing.T) {
			r, _ := shared.RoleUpdateRequest().NormalizeAndValidate()
			if mode == "name only" {
				r.Body.Description = nil
			}
			if mode == "description only" {
				r.Body.Name = nil
			}
			if mode == "no key" {
				r.IdempotencyKey = nil
			}
			if mode == "max values" {
				r.RoleID = 2147483647
				r.Version = 9223372036854775807
			}
			want := &rolev1.UpdateRoleRequest{RoleId: r.RoleID, ExpectedRoleVersion: proto.Uint64(r.Version), FieldMask: &fieldmaskpb.FieldMask{}}
			if r.Body.Name != nil {
				want.Name = proto.String(*r.Body.Name)
				want.FieldMask.Paths = append(want.FieldMask.Paths, "name")
			}
			if r.Body.Description != nil {
				want.Description = proto.String(*r.Body.Description)
				want.FieldMask.Paths = append(want.FieldMask.Paths, "description")
			}
			result := shared.UpdatedRole(want)
			if mode == "false historical" {
				result.Changed = false
				result.Role.Name = " old\t name "
				result.Role.Version = 2
			}
			if mode == "null metadata" {
				result.Role.Description = nil
				result.Role.CreatedAt = nil
				result.Role.UpdatedAt = nil
			}
			md := metadata.Pairs("authorization", "Bearer original", "x-request-id", "update", "version", "old", "idempotency-key", "old", "idempotency-key", "old2")
			ctx := metadata.NewOutgoingContext(context.Background(), md)
			calls := 0
			before, _ := json.Marshal(r)
			g, _ := gw.NewRoleUpdate(roleUpdater(func(c context.Context, p *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
				calls++
				got, _ := metadata.FromOutgoingContext(c)
				expected := md.Copy()
				expected.Delete("version")
				expected.Delete("idempotency-key")
				if r.IdempotencyKey != nil {
					expected.Set("idempotency-key", *r.IdempotencyKey)
				}
				if !proto.Equal(p, want) || !reflect.DeepEqual(got, expected) {
					t.Fatal(p, want, got)
				}
				p.RoleId = 999
				*p.ExpectedRoleVersion = 1
				p.FieldMask.Paths[0] = "status"
				if p.Name != nil {
					*p.Name = "mutated"
				}
				if p.Description != nil {
					*p.Description = "mutated"
				}
				got.Set("authorization", "mutated")
				return result, nil
			}))
			out, err := g.UpdateRole(ctx, r)
			if err != nil || calls != 1 || out.Role.ID != r.RoleID || out.Changed != result.Changed || out.Role.Name != result.Role.Name || out.Role.Status != "DISABLED" {
				t.Fatal(out, err, calls)
			}
			after, _ := json.Marshal(r)
			if string(before) != string(after) || md.Get("authorization")[0] != "Bearer original" || len(md.Get("idempotency-key")) != 2 {
				t.Fatal("input alias")
			}
			if out.Role.Description != nil {
				*out.Role.Description = "mutated"
				if *result.Role.Description == "mutated" {
					t.Fatal("response alias")
				}
			}
			if out.Role.CreatedAt != nil {
				*out.Role.CreatedAt = "mutated"
				if result.Role.CreatedAt.Nanos != 123456789 {
					t.Fatal("timestamp alias")
				}
			}
			encoded, _ := json.Marshal(out)
			var fields map[string]json.RawMessage
			_ = json.Unmarshal(encoded, &fields)
			if len(fields) != 2 || len(fields["changed"]) == 0 {
				t.Fatal(string(encoded))
			}
		})
	}
}

func updateMalformed(t *testing.T) {
	r, _ := shared.RoleUpdateRequest().NormalizeAndValidate()
	for _, mode := range []string{"nil", "nil role", "wrong target", "zero ID", "large ID", "zero app", "large app", "zero code", "negative code", "zero version", "large version", "invalid status", "bad created", "bad updated"} {
		t.Run(mode, func(t *testing.T) {
			out := shared.UpdatedRole(&rolev1.UpdateRoleRequest{RoleId: r.RoleID, ExpectedRoleVersion: &r.Version})
			switch mode {
			case "nil":
				out = nil
			case "nil role":
				out.Role = nil
			case "wrong target":
				out.Role.Id++
			case "zero ID":
				out.Role.Id = 0
			case "large ID":
				out.Role.Id = 2147483648
			case "zero app":
				out.Role.ApplicationId = 0
			case "large app":
				out.Role.ApplicationId = 2147483648
			case "zero code":
				out.Role.RoleCode = 0
			case "negative code":
				out.Role.RoleCode = -1
			case "zero version":
				out.Role.Version = 0
			case "large version":
				out.Role.Version = 1 << 63
			case "invalid status":
				out.Role.Status = "UNKNOWN"
			case "bad created":
				out.Role.CreatedAt = &timestamppb.Timestamp{Nanos: -1}
			case "bad updated":
				out.Role.UpdatedAt = &timestamppb.Timestamp{Seconds: 253402300800}
			}
			calls := 0
			g, _ := gw.NewRoleUpdate(roleUpdater(func(context.Context, *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
				calls++
				return out, nil
			}))
			got, err := g.UpdateRole(context.Background(), r)
			if err != common.ErrInternalServerError || calls != 1 || got.Role.ID != 0 {
				t.Fatal(got, err, calls)
			}
		})
	}
	calls := 0
	g, _ := gw.NewRoleUpdate(roleUpdater(func(context.Context, *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
		calls++
		return nil, context.Canceled
	}))
	if _, err := g.UpdateRole(nil, r); err == nil || calls != 0 {
		t.Fatal(err)
	}
	for _, bad := range []domain.UpdateRoleRequest{{}, {RoleID: 10, Version: 1}, {RoleID: 10, Version: 1, Body: domain.UpdateRoleBody{Name: proto.String(" ")}}} {
		if _, err := g.UpdateRole(context.Background(), bad); err == nil || calls != 0 {
			t.Fatal(err)
		}
	}
	if _, err := g.UpdateRole(context.Background(), r); err != context.Canceled || calls != 1 {
		t.Fatal(err, calls)
	}
}
