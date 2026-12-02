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

func RoleStatusScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "role status SDK guard precedence", Run: roleStatusClientConstructors}, {Name: "role status SDK context guards identity deadlines and cleanup", Run: roleStatusClientRequests}, {Name: "role status defaults through previous constructors", Run: roleStatusConstructorDefaults}, {Name: "role status retains injected catalogs assignments and access", Run: roleStatusPreservesInjectedServices}}
}
func roleStatusClientConstructors(t *testing.T) {
	transport := newTransport(t)
	for index, want := range []error{dictionary.ErrGRPCAuthTransportRequired, dictionary.ErrGRPCAuthServiceRequired, dictionary.ErrGRPCProfileServiceRequired, dictionary.ErrGRPCPasswordServiceRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrUserDetailServiceRequired, dictionary.ErrUserStatusServiceRequired, dictionary.ErrUserProfileServiceRequired, dictionary.ErrUserCreationServiceRequired, dictionary.ErrRoleCatalogServiceRequired, dictionary.ErrUserRoleManagementServiceRequired, dictionary.ErrApplicationCatalogServiceRequired, dictionary.ErrUserApplicationAccessServiceRequired, dictionary.ErrApplicationAccessServiceRequired, dictionary.ErrPermissionCatalogServiceRequired, dictionary.ErrRoleCreationServiceRequired, dictionary.ErrRoleUpdateServiceRequired, dictionary.ErrRoleStatusServiceRequired} {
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
		if _, err := authservice.NewWithRoleStatusService(tr, s, p, pw, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, creator, updater, nil); !errors.Is(err, want) {
			t.Fatal(index, err, want)
		}
	}
}

func roleStatusClientRequests(t *testing.T) {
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
				req := &rolev1.ChangeRoleStatusRequest{}
				result := &rolev1.ChangeRoleStatusResponse{}
				sdk := &mocks.RoleStatusService{Change: func(c context.Context, r *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
					calls++
					child = c
					assertRequestContext(t, c)
					if r != req {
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
				client, e := authservice.NewWithRoleStatusService(newTransport(t), failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, sdk)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = client.ChangeRoleStatus(nil, req); !errors.Is(e, dictionary.ErrGRPCAuthRequestContextRequired) {
					t.Fatal(e)
				}
				if _, e = client.ChangeRoleStatus(ctx, nil); !errors.Is(e, dictionary.ErrChangeRoleStatusRequestRequired) {
					t.Fatal(e)
				}
				if calls != 0 {
					t.Fatal("guard dispatch")
				}
				got, e := client.ChangeRoleStatus(ctx, req)
				switch mode {
				case "success":
					if e != nil || got != result {
						t.Fatal(got, e)
					}
				case "nil":
					if !errors.Is(e, dictionary.ErrChangeRoleStatusResponseRequired) {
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
