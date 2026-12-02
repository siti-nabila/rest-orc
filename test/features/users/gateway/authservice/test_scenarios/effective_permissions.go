package test_scenarios

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"sync"
	"testing"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/api-contracts/pkg/dictionary/common"
	"github.com/siti-nabila/rest-orc/internal/features/users/domain"
	gateway "github.com/siti-nabila/rest-orc/internal/features/users/gateway/authservice"
	"github.com/siti-nabila/rest-orc/test/shared/fixtures"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"google.golang.org/grpc/metadata"
)

type effectiveClient struct {
	self   func(context.Context, *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error)
	target func(context.Context, *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error)
}

func (c effectiveClient) GetMyEffectivePermissions(ctx context.Context, r *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
	return c.self(ctx, r)
}
func (c effectiveClient) GetUserEffectivePermissions(ctx context.Context, r *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
	return c.target(ctx, r)
}
func EffectivePermissionsScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "effective gateway payload complete mapping guards and failure isolation", Run: effectiveGatewayMapping}, {Name: "effective gateway concurrent ownership", Run: effectiveGatewayConcurrent}}
}

func effectiveGatewayMapping(t *testing.T) {
	if _, err := gateway.NewEffectivePermissions(nil); err == nil {
		t.Fatal("nil client")
	}
	for _, self := range []bool{true, false} {
		t.Run(map[bool]string{true: "self", false: "target"}[self], func(t *testing.T) {
			md := metadata.Pairs("authorization", "Bearer actor", "x-request-id", "effective", "version", "88", "idempotency-key", "parent")
			ctx, cancel := context.WithCancel(metadata.NewOutgoingContext(context.Background(), md))
			defer cancel()
			calls := 0
			result := fixtures.EffectivePermissionsResponse(23)
			var failure error
			check := func(c context.Context) (*userv1.GetEffectivePermissionsResponse, error) {
				calls++
				actual, _ := metadata.FromOutgoingContext(c)
				want := md.Copy()
				want.Delete("version")
				want.Delete("idempotency-key")
				if !reflect.DeepEqual(actual, want) || c.Done() != ctx.Done() {
					t.Fatal(actual)
				}
				actual.Set("x-request-id", "dependency mutation")
				return result, failure
			}
			g, _ := gateway.NewEffectivePermissions(effectiveClient{self: func(c context.Context, r *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
				if !self || r.ApplicationCode != "sales" {
					t.Fatal(r)
				}
				r.ApplicationCode = "iam"
				return check(c)
			}, target: func(c context.Context, r *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
				if self || r.UserId != 23 || r.ApplicationCode != "sales" {
					t.Fatal(r)
				}
				r.UserId = 99
				r.ApplicationCode = "iam"
				return check(c)
			}})
			read := func(c context.Context, id uint64, q domain.EffectivePermissionsQuery) (domain.EffectivePermissions, error) {
				if self {
					return g.GetMyEffectivePermissions(c, id, q)
				}
				return g.GetUserEffectivePermissions(c, id, q)
			}
			q := domain.EffectivePermissionsQuery{ApplicationCode: "sales"}
			for _, bad := range []struct {
				c  context.Context
				id uint64
				q  domain.EffectivePermissionsQuery
			}{{nil, 23, q}, {ctx, 0, q}, {ctx, 2147483648, q}, {ctx, 23, domain.EffectivePermissionsQuery{ApplicationCode: " sales "}}} {
				if _, err := read(bad.c, bad.id, bad.q); err == nil {
					t.Fatal("direct input accepted")
				}
			}
			if calls != 0 {
				t.Fatal("guard dispatch")
			}
			out, err := read(ctx, 23, q)
			if err != nil {
				t.Fatal(err)
			}
			b, _ := json.Marshal(out)
			var body struct{ Data json.RawMessage }
			_ = json.Unmarshal([]byte(fixtures.EffectivePermissionsBody), &body)
			if string(b) != string(body.Data) {
				t.Fatal(string(b))
			}
			out.Permissions[0].Code = "changed"
			out.Permissions[0].Roles[0].Code = "changed"
			if result.Permissions[0].Code != "sales.invoice.read" || result.Permissions[0].Roles[0].Code != "sales_reader" || md.Get("x-request-id")[0] != "effective" || md.Get("version")[0] != "88" || q.ApplicationCode != "sales" {
				t.Fatal("aliased input/result")
			}
			for _, v := range []uint64{1, 9007199254740993, 9223372036854775807} {
				result = fixtures.EffectivePermissionsResponse(23)
				result.Version = v
				result.Permissions[0].Roles[0].Code = " Legacy / Code "
				out, err = read(ctx, 23, q)
				if err != nil || out.Version != strconv.FormatUint(v, 10) || out.Permissions[0].Roles[0].Code != " Legacy / Code " {
					t.Fatal(out, err)
				}
			}
			for _, status := range []string{"ACTIVE", "PENDING", "SUSPENDED", "DEACTIVATED"} {
				result = fixtures.EffectivePermissionsResponse(23)
				result.UserStatus = status
				out, err = read(ctx, 23, q)
				if self && status != "ACTIVE" {
					if !errors.Is(err, common.ErrInternalServerError) {
						t.Fatal(err)
					}
				} else if err != nil || out.UserStatus != status {
					t.Fatal(out, err)
				}
			}
			for name, change := range fixtures.InvalidEffectivePermissionsCases() {
				t.Run(name, func(t *testing.T) {
					result = fixtures.EffectivePermissionsResponse(23)
					change(result)
					before := calls
					out, err := read(ctx, 23, q)
					if !errors.Is(err, common.ErrInternalServerError) || out.UserID != 0 || calls != before+1 {
						t.Fatal(out, err, calls)
					}
				})
			}
			result = nil
			if _, err = read(ctx, 23, q); !errors.Is(err, common.ErrInternalServerError) {
				t.Fatal(err)
			}
			failure = errors.New("private dependency")
			if _, err = read(ctx, 23, q); err != failure {
				t.Fatal(err)
			}
			failure = nil
			result = fixtures.EffectivePermissionsResponse(23)
			result.Permissions = nil
			out, err = read(ctx, 23, q)
			if err != nil || out.Permissions == nil || len(out.Permissions) != 0 {
				t.Fatal(out, err)
			}
		})
	}
}

func effectiveGatewayConcurrent(t *testing.T) {
	const count = 16
	arrived := make(chan struct{}, count)
	release := make(chan struct{})
	read := func(c context.Context, id uint64, app string) (*userv1.GetEffectivePermissionsResponse, error) {
		arrived <- struct{}{}
		<-release
		md, _ := metadata.FromOutgoingContext(c)
		if md.Get("x-request-id")[0] != strconv.FormatUint(id, 10) {
			t.Error("crossed metadata")
		}
		r := fixtures.EffectivePermissionsResponse(id)
		r.Permissions[0].Code = app + ".invoice.read"
		r.Permissions[1].Code = app + ".invoice.write"
		return r, nil
	}
	g, _ := gateway.NewEffectivePermissions(effectiveClient{target: func(c context.Context, r *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
		return read(c, r.UserId, r.ApplicationCode)
	}})
	var wg sync.WaitGroup
	for i := 1; i <= count; i++ {
		wg.Add(1)
		go func(id uint64) {
			defer wg.Done()
			app := "app" + strconv.FormatUint(id, 10)
			ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("x-request-id", strconv.FormatUint(id, 10)))
			out, err := g.GetUserEffectivePermissions(ctx, id, domain.EffectivePermissionsQuery{ApplicationCode: app})
			if err != nil || out.UserID != id || out.Permissions[0].Code != app+".invoice.read" {
				t.Error(out, err)
			}
		}(uint64(i))
	}
	for i := 0; i < count; i++ {
		<-arrived
	}
	close(release)
	wg.Wait()
}
