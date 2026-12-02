package test_scenarios

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func EffectivePermissionsScenarios() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "effective constructor retains auth profile session and user injections", Run: effectivePreservesAuthAndUserServices}, {Name: "effective permission SDK context guards errors cleanup", Run: effectiveClientRequests}, {Name: "effective defaults preserve all older constructors", Run: effectiveConstructorDefaults}, {Name: "effective constructor retains previous injections", Run: effectivePreservesInjectedServices}, {Name: "effective constructor guard precedence", Run: effectiveClientConstructors}}
}

func newEffectiveClient(t *testing.T, tr *grpcclient.Client, sdk authservice.EffectivePermissionsService) (*authservice.Client, error) {
	t.Helper()
	return authservice.NewWithEffectivePermissionsService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{}, &mocks.RolePermissionReplacementService{}, sdk)
}

func effectiveClientRequests(t *testing.T) {
	for _, self := range []bool{true, false} {
		for _, mode := range []string{"success", "nil", "error", "cancel", "timeout", "client deadline"} {
			t.Run(map[bool]string{true: "self", false: "target"}[self]+"/"+mode, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx, cancel := context.WithTimeout(requestContext(), 100*time.Millisecond)
					defer cancel()
					if mode == "client deadline" {
						ctx = requestContext()
					}
					if mode == "cancel" {
						cancel()
					}
					calls := 0
					var child context.Context
					result := &userv1.GetEffectivePermissionsResponse{UserId: 17}
					invoke := func(c context.Context) (*userv1.GetEffectivePermissionsResponse, error) {
						calls++
						child = c
						assertRequestContext(t, c)
						d, ok := c.Deadline()
						if !ok {
							t.Fatal("unbounded request")
						}
						if parent, ok := ctx.Deadline(); ok && !d.Equal(parent) {
							t.Fatal("extended deadline")
						}
						switch mode {
						case "nil":
							return nil, nil
						case "error":
							return result, errDependency
						case "cancel":
							return nil, c.Err()
						case "timeout", "client deadline":
							<-c.Done()
							return nil, c.Err()
						}
						return result, nil
					}
					selfReq := &userv1.GetMyEffectivePermissionsRequest{ApplicationCode: "sales"}
					targetReq := &userv1.GetUserEffectivePermissionsRequest{UserId: 23, ApplicationCode: "sales"}
					sdk := &mocks.EffectivePermissionsService{Self: func(c context.Context, r *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
						if !self || r != selfReq {
							t.Fatal("wrong self payload")
						}
						return invoke(c)
					}, Target: func(c context.Context, r *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
						if self || r != targetReq {
							t.Fatal("wrong target payload")
						}
						return invoke(c)
					}}
					client, err := newEffectiveClient(t, newTransport(t), sdk)
					if err != nil {
						t.Fatal(err)
					}
					if _, err = client.GetMyEffectivePermissions(nil, selfReq); !errors.Is(err, dictionary.ErrGRPCAuthRequestContextRequired) {
						t.Fatal(err)
					}
					if _, err = client.GetUserEffectivePermissions(nil, targetReq); !errors.Is(err, dictionary.ErrGRPCAuthRequestContextRequired) {
						t.Fatal(err)
					}
					if _, err = client.GetMyEffectivePermissions(ctx, nil); !errors.Is(err, dictionary.ErrGetMyEffectivePermissionsRequestRequired) {
						t.Fatal(err)
					}
					if _, err = client.GetUserEffectivePermissions(ctx, nil); !errors.Is(err, dictionary.ErrGetUserEffectivePermissionsRequestRequired) {
						t.Fatal(err)
					}
					if calls != 0 {
						t.Fatal("guard dispatch")
					}
					var got *userv1.GetEffectivePermissionsResponse
					if self {
						got, err = client.GetMyEffectivePermissions(ctx, selfReq)
					} else {
						got, err = client.GetUserEffectivePermissions(ctx, targetReq)
					}
					switch mode {
					case "success":
						if err != nil || got != result {
							t.Fatal(got, err)
						}
					case "nil":
						if !errors.Is(err, dictionary.ErrEffectivePermissionsResponseRequired) {
							t.Fatal(err)
						}
					case "error":
						if err != errDependency {
							t.Fatal(err)
						}
					case "cancel":
						if !errors.Is(err, context.Canceled) {
							t.Fatal(err)
						}
					default:
						if !errors.Is(err, context.DeadlineExceeded) {
							t.Fatal(err)
						}
					}
					if calls != 1 || child == nil || child.Err() == nil {
						t.Fatal("dispatch/cleanup", calls)
					}
				})
			})
		}
	}
}
func effectiveClientConstructors(t *testing.T) {
	transport := newTransport(t)
	for index, want := range []error{dictionary.ErrGRPCAuthTransportRequired, dictionary.ErrGRPCAuthServiceRequired, dictionary.ErrGRPCProfileServiceRequired, dictionary.ErrGRPCPasswordServiceRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrUserDetailServiceRequired, dictionary.ErrUserStatusServiceRequired, dictionary.ErrUserProfileServiceRequired, dictionary.ErrUserCreationServiceRequired, dictionary.ErrRoleCatalogServiceRequired, dictionary.ErrUserRoleManagementServiceRequired, dictionary.ErrApplicationCatalogServiceRequired, dictionary.ErrUserApplicationAccessServiceRequired, dictionary.ErrApplicationAccessServiceRequired, dictionary.ErrPermissionCatalogServiceRequired, dictionary.ErrRoleCreationServiceRequired, dictionary.ErrRoleUpdateServiceRequired, dictionary.ErrRoleStatusServiceRequired, dictionary.ErrRolePermissionReplacementServiceRequired, dictionary.ErrEffectivePermissionsServiceRequired} {
		tr := transport
		var s authservice.Service = failByDefaultService(t)
		var p authservice.ProfileService = &mocks.ProfileService{}
		var pw authservice.PasswordService = &mocks.PasswordService{}
		var session authservice.SessionService = &mocks.SessionService{}
		var self authservice.SelfSessionService = &mocks.SelfSessionService{}
		var admin authservice.AdminSessionService = &mocks.AdminSessionService{}
		// All later dependencies are nil so the first missing one controls the error.
		if index == 0 {
			tr = nil
		}
		if index <= 1 {
			s = nil
		}
		if index <= 2 {
			p = nil
		}
		if index <= 3 {
			pw = nil
		}
		if index <= 4 {
			session = nil
		}
		if index <= 5 {
			self = nil
		}
		if index <= 6 {
			admin = nil
		}
		var detail authservice.UserDetailService = &mocks.UserDetailService{}
		if index <= 7 {
			detail = nil
		}
		var status authservice.UserStatusService = &mocks.UserStatusService{}
		if index <= 8 {
			status = nil
		}
		var userProfile authservice.UserProfileService = &mocks.UserProfileService{}
		if index <= 9 {
			userProfile = nil
		}
		var creation authservice.UserCreationService = &mocks.UserCreationService{}
		if index <= 10 {
			creation = nil
		}
		var roles authservice.RoleCatalogService = &mocks.RoleCatalogService{}
		if index <= 11 {
			roles = nil
		}
		var assignments authservice.UserRoleManagementService = &mocks.UserRoleManagementService{}
		if index <= 12 {
			assignments = nil
		}
		var applications authservice.ApplicationCatalogService = &mocks.ApplicationCatalogService{}
		if index <= 13 {
			applications = nil
		}
		var reads authservice.UserApplicationAccessService = &mocks.ApplicationAccessService{}
		if index <= 14 {
			reads = nil
		}
		var commands authservice.ApplicationAccessService = &mocks.ApplicationAccessService{}
		if index <= 15 {
			commands = nil
		}
		var permissions authservice.PermissionCatalogService = &mocks.PermissionCatalogService{}
		if index <= 16 {
			permissions = nil
		}
		var creator authservice.RoleCreationService = &mocks.RoleCreationService{}
		if index <= 17 {
			creator = nil
		}
		var updater authservice.RoleUpdateService = &mocks.RoleUpdateService{}
		if index <= 18 {
			updater = nil
		}
		var roleStatus authservice.RoleStatusService = &mocks.RoleStatusService{}
		if index <= 19 {
			roleStatus = nil
		}
		var replacement authservice.RolePermissionReplacementService = &mocks.RolePermissionReplacementService{}
		if index <= 20 {
			replacement = nil
		}
		if _, err := authservice.NewWithEffectivePermissionsService(tr, s, p, pw, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, creator, updater, roleStatus, replacement, nil); !errors.Is(err, want) {
			t.Fatal(index, err, want)
		}
	}
}
