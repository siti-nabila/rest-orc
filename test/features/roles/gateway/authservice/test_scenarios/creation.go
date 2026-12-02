package test_scenarios

import (
	"context"
	"encoding/json"
	"fmt"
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
	"google.golang.org/protobuf/types/known/timestamppb"
)

type roleCreator func(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error)

func (f roleCreator) CreateRole(c context.Context, r *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
	return f(c, r)
}
func RoleCreationScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "creation exact payload metadata original identity safe results and ownership", Run: creationMapping}, {Name: "creation malformed success fails whole result without recovery", Run: creationMalformed}}
}

func creationMapping(t *testing.T) {
	if _, err := gw.NewRoleCreation(nil); err == nil {
		t.Fatal("nil client")
	}
	for _, mode := range []string{"selected empty", "omitted description", "nonempty description", "empty permissions", "large set", "max identities"} {
		t.Run(mode, func(t *testing.T) {
			r, _ := shared.RoleCreationRequest().NormalizeAndValidate()
			if mode == "omitted description" {
				r.Body.Description = nil
			}
			if mode == "nonempty description" {
				v := "Description 审"
				r.Body.Description = &v
			}
			if mode == "empty permissions" {
				r.Body.PermissionCodes = nil
			}
			if mode == "large set" {
				r.Body.PermissionCodes = nil
				for i := 0; i < 40; i++ {
					r.Body.PermissionCodes = append(r.Body.PermissionCodes, fmt.Sprintf("clm.doc_%d.read", i))
				}
			}
			want := &rolev1.CreateRoleRequest{ApplicationCode: *r.Body.ApplicationCode, Code: *r.Body.Code, Name: *r.Body.Name, Description: r.Body.Description, PermissionCodes: append([]string(nil), r.Body.PermissionCodes...)}
			result := shared.CreatedRole(want)
			if mode == "max identities" {
				result.Role.Id = 2147483647
				result.Role.ApplicationId = 2147483647
				result.Role.RoleCode = 2147483647
				for _, p := range result.Permissions {
					p.ApplicationId = 2147483647
				}
			}
			if len(result.Permissions) > 1 {
				result.Permissions[0], result.Permissions[1] = result.Permissions[1], result.Permissions[0]
			}
			md := metadata.Pairs("authorization", "Bearer creator", "x-request-id", "creation", "version", "old", "idempotency-key", "old", "idempotency-key", "old2")
			ctx := metadata.NewOutgoingContext(context.Background(), md)
			calls := 0
			g, _ := gw.NewRoleCreation(roleCreator(func(c context.Context, p *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
				calls++
				actual, _ := metadata.FromOutgoingContext(c)
				expected := md.Copy()
				expected.Delete("version")
				expected.Set("idempotency-key", r.IdempotencyKey)
				if !reflect.DeepEqual(actual, expected) || !proto.Equal(p, want) {
					t.Fatal(p, actual, want)
				}
				p.Code = "dependency mutation"
				if p.Description != nil {
					*p.Description = "mutated"
				}
				if len(p.PermissionCodes) > 0 {
					p.PermissionCodes[0] = "mutated"
				}
				actual.Set("authorization", "mutated")
				return result, nil
			}))
			out, err := g.CreateRole(ctx, r)
			if err != nil || calls != 1 || out.Role.Code != "clm.reviewer" || out.Role.Version != "1" || out.Role.IsSystem || out.Role.Status != "ACTIVE" || out.Permissions == nil {
				t.Fatal(out, err)
			}
			if *r.Body.Code != "clm.reviewer" || r.Body.Description != nil && *r.Body.Description == "mutated" || len(r.Body.PermissionCodes) > 0 && r.Body.PermissionCodes[0] == "mutated" {
				t.Fatal("input alias")
			}
			if len(out.Permissions) > 0 {
				if out.Permissions[0].Code != result.Permissions[0].Code {
					t.Fatal("response reordered")
				}
				out.Permissions[0].Code = "changed"
				if result.Permissions[0].Code == "changed" {
					t.Fatal("response alias")
				}
			}
			if out.Role.Description != nil {
				*out.Role.Description = "changed"
				if *result.Role.Description == "changed" {
					t.Fatal("nullable alias")
				}
			}
			*out.Role.CreatedAt = "changed"
			if result.Role.CreatedAt.Nanos != 123456789 || md.Get("authorization")[0] != "Bearer creator" || len(md.Get("idempotency-key")) != 2 {
				t.Fatal("parent/result alias")
			}
			encoded, _ := json.Marshal(out)
			var detail map[string]json.RawMessage
			_ = json.Unmarshal(encoded, &detail)
			var role map[string]json.RawMessage
			_ = json.Unmarshal(detail["role"], &role)
			if len(detail) != 2 || len(role) != 13 {
				t.Fatal(string(encoded))
			}
		})
	}
}

func creationMalformed(t *testing.T) {
	r, _ := shared.RoleCreationRequest().NormalizeAndValidate()
	p := &rolev1.CreateRoleRequest{ApplicationCode: "clm", Code: "clm.reviewer", Name: "审核员", PermissionCodes: r.Body.PermissionCodes}
	for _, mode := range []string{"nil response", "nil role", "zero role", "large role", "zero app", "large app", "zero numeric code", "negative numeric code", "zero version", "later version", "large version", "disabled", "system", "wrong code", "wrong app code", "bad created", "bad updated", "nil permission", "zero permission", "large permission", "duplicate permission ID", "duplicate code", "cross app ID", "cross app code", "missing code", "extra code", "different code"} {
		t.Run(mode, func(t *testing.T) {
			out := shared.CreatedRole(p)
			switch mode {
			case "nil response":
				out = nil
			case "nil role":
				out.Role = nil
			case "zero role":
				out.Role.Id = 0
			case "large role":
				out.Role.Id = 2147483648
			case "zero app":
				out.Role.ApplicationId = 0
			case "large app":
				out.Role.ApplicationId = 2147483648
			case "zero numeric code":
				out.Role.RoleCode = 0
			case "negative numeric code":
				out.Role.RoleCode = -1
			case "zero version":
				out.Role.Version = 0
			case "later version":
				out.Role.Version = 2
			case "large version":
				out.Role.Version = 1 << 63
			case "disabled":
				out.Role.Status = "DISABLED"
			case "system":
				out.Role.IsSystem = true
			case "wrong code":
				out.Role.Code = "clm.other"
			case "wrong app code":
				out.Role.ApplicationCode = "iam"
			case "bad created":
				out.Role.CreatedAt = &timestamppb.Timestamp{Nanos: -1}
			case "bad updated":
				out.Role.UpdatedAt = &timestamppb.Timestamp{Seconds: 253402300800}
			case "nil permission":
				out.Permissions[1] = nil
			case "zero permission":
				out.Permissions[1].Id = 0
			case "large permission":
				out.Permissions[1].Id = 2147483648
			case "duplicate permission ID":
				out.Permissions[1].Id = out.Permissions[0].Id
			case "duplicate code":
				out.Permissions[1].Code = out.Permissions[0].Code
			case "cross app ID":
				out.Permissions[1].ApplicationId = 6
			case "cross app code":
				out.Permissions[1].ApplicationCode = "iam"
			case "missing code":
				out.Permissions = out.Permissions[:1]
			case "extra code":
				out.Permissions = append(out.Permissions, out.Permissions[0])
			case "different code":
				out.Permissions[1].Code = "clm.other.read"
			}
			calls := 0
			g, _ := gw.NewRoleCreation(roleCreator(func(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
				calls++
				return out, nil
			}))
			got, err := g.CreateRole(context.Background(), r)
			if err != common.ErrInternalServerError || got.Role.ID != 0 || got.Permissions != nil || calls != 1 {
				t.Fatal(got, err, calls)
			}
		})
	}
	calls := 0
	failure := context.Canceled
	g, _ := gw.NewRoleCreation(roleCreator(func(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
		calls++
		return shared.CreatedRole(p), failure
	}))
	if _, err := g.CreateRole(nil, r); err == nil || calls != 0 {
		t.Fatal(err)
	}
	if _, err := g.CreateRole(context.Background(), domain.CreateRoleRequest{}); err == nil || calls != 0 {
		t.Fatal(err)
	}
	blank := r
	space := " "
	blank.Body.Name = &space
	if _, err := g.CreateRole(context.Background(), blank); err == nil || calls != 0 {
		t.Fatal("blank direct name dispatched", err)
	}
	if got, err := g.CreateRole(context.Background(), r); err != failure || got.Role.ID != 0 || calls != 1 {
		t.Fatal(got, err)
	}
	r.Body.PermissionCodes = nil
	p.PermissionCodes = nil
	out := shared.CreatedRole(p)
	out.Role.Description = nil
	out.Role.CreatedAt = nil
	out.Role.UpdatedAt = nil
	g, _ = gw.NewRoleCreation(roleCreator(func(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) { return out, nil }))
	if got, err := g.CreateRole(context.Background(), r); err != nil || got.Role.Description != nil || got.Role.CreatedAt != nil || got.Permissions == nil {
		t.Fatal(got, err)
	}
}
