package test_scenarios

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"

	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/roles/domain"
	gw "github.com/siti-nabila/rest-orc/internal/features/roles/gateway/authservice"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type replacementClient func(context.Context, *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error)

func (f replacementClient) ReplaceRolePermissions(c context.Context, r *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
	return f(c, r)
}
func PermissionReplacementScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "replacement payload original set metadata and safe result ownership", Run: replacementMapping}, {Name: "replacement invalid direct input and malformed success never retry", Run: replacementMalformed}, {Name: "concurrent replacement sets and metadata are independently owned", Run: replacementConcurrent}}
}
func replacementMapping(t *testing.T) {
	if _, err := gw.NewRolePermissionReplacement(nil); err == nil {
		t.Fatal("nil client")
	}
	for _, mode := range []string{"no-op", "changed", "clear", "ordered", "original replay", "maximum"} {
		t.Run(mode, func(t *testing.T) {
			r := shared.RolePermissionReplacementRequest()
			if mode == "clear" {
				r.Permissions = &domain.PermissionSet{}
			}
			if mode == "ordered" {
				r.Permissions.Codes = append(r.Permissions.Codes, "clm.contract.approve")
			}
			if mode == "maximum" {
				r.RoleID = 2147483647
				r.Version = 9223372036854775807
			}
			normalized, err := r.NormalizeAndValidate()
			if err != nil {
				t.Fatal(err)
			}
			want := &rolev1.ReplaceRolePermissionsRequest{RoleId: r.RoleID, Permissions: &rolev1.PermissionSet{Codes: append([]string{}, normalized.Permissions.Codes...)}, Reason: "调整审核权限", ExpectedRoleVersion: proto.Uint64(r.Version)}
			result := shared.ReplacedRolePermissions(want)
			if mode == "changed" {
				result.Changed = true
			}
			if mode == "ordered" {
				result.Permissions[0], result.Permissions[1] = result.Permissions[1], result.Permissions[0]
			}
			if mode == "original replay" {
				result.Role.Version = 2
				result.Role.Description = nil
				result.Role.CreatedAt = nil
			}
			md := metadata.Pairs("authorization", "Bearer owner", "x-request-id", "replacement", "version", "old", "idempotency-key", "old", "idempotency-key", "old2")
			ctx := metadata.NewOutgoingContext(context.Background(), md)
			calls := 0
			g, _ := gw.NewRolePermissionReplacement(replacementClient(func(c context.Context, p *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
				calls++
				actual, _ := metadata.FromOutgoingContext(c)
				expected := md.Copy()
				expected.Delete("version")
				expected.Set("idempotency-key", r.IdempotencyKey)
				if p.Permissions == nil || !proto.Equal(p, want) || !reflect.DeepEqual(actual, expected) {
					t.Fatal(p, want, actual)
				}
				if len(p.Permissions.Codes) > 0 {
					p.Permissions.Codes[0] = "mutated"
				}
				p.RoleId = 99
				*p.ExpectedRoleVersion = 1
				p.Reason = "mutated"
				actual.Set("authorization", "changed")
				return result, nil
			}))
			out, err := g.ReplaceRolePermissions(ctx, r)
			if err != nil || calls != 1 || out.Role.ID != r.RoleID || out.Changed != result.Changed || out.Permissions == nil || len(out.Permissions) != len(want.Permissions.Codes) {
				t.Fatal(out, err, calls)
			}
			if mode == "original replay" && (out.Role.Version != "2" || out.Role.Description != nil || out.Role.CreatedAt != nil) {
				t.Fatal(out)
			}
			if mode == "ordered" && out.Permissions[0].Code != "clm.contract.read" {
				t.Fatal("reordered backend result")
			}
			if *r.Reason != " 调整审核权限 \t " || md.Get("authorization")[0] != "Bearer owner" || len(md.Get("idempotency-key")) != 2 {
				t.Fatal("parent alias")
			}
			if mode != "clear" && r.Permissions.Codes[0] != " clm.contract.read " {
				t.Fatal("input slice alias")
			}
			if out.Role.Description != nil {
				*out.Role.Description = "caller"
				if *result.Role.Description == "caller" {
					t.Fatal("response pointer alias")
				}
			}
			if len(out.Permissions) > 0 {
				out.Permissions[0].Description = "caller"
				if result.Permissions[0].Description == "caller" {
					t.Fatal("response slice alias")
				}
			}
		})
	}
}
func replacementMalformed(t *testing.T) {
	r := shared.RolePermissionReplacementRequest()
	want := &rolev1.ReplaceRolePermissionsRequest{RoleId: 10, Permissions: &rolev1.PermissionSet{Codes: []string{"clm.contract.read"}}, ExpectedRoleVersion: proto.Uint64(r.Version)}
	for _, mode := range []string{"nil", "nil role", "wrong role", "zero role", "large role", "zero app", "large app", "role code", "zero version", "large version", "status", "timestamp", "nil permission", "zero permission", "large permission", "app ID", "app code", "namespace", "missing", "extra", "duplicate ID", "duplicate code"} {
		t.Run(mode, func(t *testing.T) {
			result := shared.ReplacedRolePermissions(want)
			switch mode {
			case "nil":
				result = nil
			case "nil role":
				result.Role = nil
			case "wrong role":
				result.Role.Id = 11
			case "zero role":
				result.Role.Id = 0
			case "large role":
				result.Role.Id = 2147483648
			case "zero app":
				result.Role.ApplicationId = 0
			case "large app":
				result.Role.ApplicationId = 2147483648
			case "role code":
				result.Role.RoleCode = 0
			case "zero version":
				result.Role.Version = 0
			case "large version":
				result.Role.Version = 1 << 63
			case "status":
				result.Role.Status = "UNKNOWN"
			case "timestamp":
				result.Role.UpdatedAt = &timestamppb.Timestamp{Nanos: -1}
			case "nil permission":
				result.Permissions[0] = nil
			case "zero permission":
				result.Permissions[0].Id = 0
			case "large permission":
				result.Permissions[0].Id = 2147483648
			case "app ID":
				result.Permissions[0].ApplicationId = 6
			case "app code":
				result.Permissions[0].ApplicationCode = "other"
			case "namespace":
				result.Permissions[0].Code = "other.contract.read"
			case "missing":
				result.Permissions = nil
			case "extra":
				result.Permissions = append(result.Permissions, &permissionv1.PermissionItem{Id: 8, Code: "clm.contract.approve"})
			case "duplicate ID", "duplicate code":
				result.Permissions = append(result.Permissions, proto.Clone(result.Permissions[0]).(*permissionv1.PermissionItem))
			}
			request := r
			if mode == "duplicate ID" || mode == "duplicate code" {
				request.Permissions = &domain.PermissionSet{Codes: []string{"clm.contract.read", "clm.contract.approve"}}
				if mode == "duplicate ID" {
					result.Permissions[1].Code = "clm.contract.approve"
				} else {
					result.Permissions[1].Id = 8
				}
			}
			calls := 0
			g, _ := gw.NewRolePermissionReplacement(replacementClient(func(context.Context, *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
				calls++
				return result, nil
			}))
			got, err := g.ReplaceRolePermissions(context.Background(), request)
			if err != common.ErrInternalServerError || calls != 1 || got.Role.ID != 0 {
				t.Fatal(got, err, calls)
			}
		})
	}
	calls := 0
	g, _ := gw.NewRolePermissionReplacement(replacementClient(func(context.Context, *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
		calls++
		return nil, context.Canceled
	}))
	if _, err := g.ReplaceRolePermissions(nil, r); err == nil || calls != 0 {
		t.Fatal(err)
	}
	if _, err := g.ReplaceRolePermissions(context.Background(), domain.ReplaceRolePermissionsRequest{}); err == nil || calls != 0 {
		t.Fatal(err)
	}
	if _, err := g.ReplaceRolePermissions(context.Background(), r); err != context.Canceled || calls != 1 {
		t.Fatal(err, calls)
	}
}
func replacementConcurrent(t *testing.T) {
	g, _ := gw.NewRolePermissionReplacement(replacementClient(func(c context.Context, r *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
		md, _ := metadata.FromOutgoingContext(c)
		want := fmt.Sprintf("key-%d", r.RoleId)
		if !reflect.DeepEqual(md.Get("idempotency-key"), []string{want}) || len(md.Get("version")) != 0 {
			t.Error(md)
		}
		return shared.ReplacedRolePermissions(r), nil
	}))
	var wg sync.WaitGroup
	for i := 1; i <= 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			r := shared.RolePermissionReplacementRequest()
			r.RoleID = uint64(id)
			r.IdempotencyKey = fmt.Sprintf("key-%d", id)
			md := metadata.Pairs("version", "old", "idempotency-key", "old")
			out, err := g.ReplaceRolePermissions(metadata.NewOutgoingContext(context.Background(), md), r)
			if err != nil || out.Role.ID != uint64(id) || md.Get("idempotency-key")[0] != "old" {
				t.Error(out, err)
			}
		}(i)
	}
	wg.Wait()
}
