package test_scenarios

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func RolePermissionReplacementScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "role permission replacement SDK guard precedence", Run: rolePermissionReplacementClientConstructors}, {Name: "role permission replacement SDK context guards identity deadlines and cleanup", Run: rolePermissionReplacementClientRequests}, {Name: "role permission replacement defaults through previous constructors", Run: rolePermissionReplacementConstructorDefaults}, {Name: "role permission replacement retains injected catalogs assignments and access", Run: rolePermissionReplacementPreservesInjectedServices}}
}
func rolePermissionReplacementClientConstructors(t *testing.T) {
	transport := newTransport(t)
	for index, want := range []error{dictionary.ErrGRPCAuthTransportRequired, dictionary.ErrGRPCAuthServiceRequired, dictionary.ErrGRPCProfileServiceRequired, dictionary.ErrGRPCPasswordServiceRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrUserDetailServiceRequired, dictionary.ErrUserStatusServiceRequired, dictionary.ErrUserProfileServiceRequired, dictionary.ErrUserCreationServiceRequired, dictionary.ErrRoleCatalogServiceRequired, dictionary.ErrUserRoleManagementServiceRequired, dictionary.ErrApplicationCatalogServiceRequired, dictionary.ErrUserApplicationAccessServiceRequired, dictionary.ErrApplicationAccessServiceRequired, dictionary.ErrPermissionCatalogServiceRequired, dictionary.ErrRoleCreationServiceRequired, dictionary.ErrRoleUpdateServiceRequired, dictionary.ErrRoleStatusServiceRequired, dictionary.ErrRolePermissionReplacementServiceRequired} {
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
		if _, err := authservice.NewWithRolePermissionReplacementService(tr, s, p, pw, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, creator, updater, roleStatus, nil); !errors.Is(err, want) {
			t.Fatal(index, err, want)
		}
	}
}

func rolePermissionReplacementClientRequests(t *testing.T) {
	for _, mode := range []string{"success", "nil", "error", "cancel", "timeout", "client deadline"} {
		t.Run(mode, func(t *testing.T) {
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
				version := uint64(9007199254740993)
				req := &rolev1.ReplaceRolePermissionsRequest{RoleId: 10, Permissions: &rolev1.PermissionSet{Codes: []string{}}, Reason: "审核权限", ExpectedRoleVersion: &version}
				result := &rolev1.ReplaceRolePermissionsResponse{}
				sdk := &mocks.RolePermissionReplacementService{Replace: func(c context.Context, r *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
					calls++
					child = c
					assertRequestContext(t, c)
					if r != req || r.Permissions == nil || len(r.Permissions.Codes) != 0 || r.ExpectedRoleVersion == nil || *r.ExpectedRoleVersion != 9007199254740993 || r.Reason != "审核权限" {
						t.Fatal("request identity")
					}
					d, ok := c.Deadline()
					if !ok {
						t.Fatal("missing deadline")
					}
					if parent, has := ctx.Deadline(); has && !d.Equal(parent) {
						t.Fatal("extended deadline")
					}
					switch mode {
					case "nil":
						return nil, nil
					case "error":
						return result, errDependency
					case "cancel":
						return result, c.Err()
					case "timeout", "client deadline":
						<-c.Done()
						return nil, c.Err()
					}
					return result, nil
				}}
				client, e := authservice.NewWithRolePermissionReplacementService(newTransport(t), failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{}, sdk)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = client.ReplaceRolePermissions(nil, req); !errors.Is(e, dictionary.ErrGRPCAuthRequestContextRequired) {
					t.Fatal(e)
				}
				if _, e = client.ReplaceRolePermissions(ctx, nil); !errors.Is(e, dictionary.ErrReplaceRolePermissionsRequestRequired) {
					t.Fatal(e)
				}
				if calls != 0 {
					t.Fatal("guard dispatch")
				}
				got, e := client.ReplaceRolePermissions(ctx, req)
				switch mode {
				case "success":
					if e != nil || got != result {
						t.Fatal(got, e)
					}
				case "nil":
					if !errors.Is(e, dictionary.ErrReplaceRolePermissionsResponseRequired) {
						t.Fatal(e)
					}
				case "error":
					if e != errDependency {
						t.Fatal(e)
					}
				case "cancel":
					if !errors.Is(e, context.Canceled) {
						t.Fatal(e)
					}
				case "timeout", "client deadline":
					if !errors.Is(e, context.DeadlineExceeded) {
						t.Fatal(e)
					}
				}
				if calls != 1 || child == nil || child.Err() == nil {
					t.Fatal("dispatch or cleanup", calls)
				}
			})
		})
	}
}
