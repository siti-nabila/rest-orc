package test_scenarios

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/pkg/dictionary"
	"github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func AccessEvaluationScenarios() []testutils.Scenario {
	return []testutils.Scenario{{Name: "evaluation SDK nil context pointer identity error deadlines and cleanup", Run: evaluationClientRequests}, {Name: "evaluation SDK constructor guard precedence", Run: evaluationClientConstructors}, {Name: "evaluation defaults across all older constructors", Run: evaluationConstructorDefaults}, {Name: "evaluation constructor retains earlier injected catalogs and commands", Run: evaluationPreservesInjectedServices}, {Name: "evaluation constructor retains earlier auth users and session injections", Run: evaluationPreservesAuthAndUserServices}}
}
func newEvaluationClient(t *testing.T, tr *grpcclient.Client, sdk authservice.AccessEvaluationService) (*authservice.Client, error) {
	t.Helper()
	return authservice.NewWithAccessEvaluationService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{}, &mocks.RolePermissionReplacementService{}, &mocks.EffectivePermissionsService{}, &mocks.AuditLogService{}, sdk)
}
func evaluationClientRequests(t *testing.T) {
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
				req := &authorizationv1.EvaluateAccessRequest{ApplicationCode: "clm", PermissionCode: "clm.document.read"}
				result := &authorizationv1.EvaluateAccessResponse{}
				sdk := &mocks.AccessEvaluationService{Evaluate: func(c context.Context, r *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
					calls++
					child = c
					assertRequestContext(t, c)
					if r != req || r.ApplicationCode != "clm" || r.PermissionCode != "clm.document.read" {
						t.Fatal("payload identity")
					}
					d, ok := c.Deadline()
					if !ok {
						t.Fatal("unbounded context")
					}
					if p, ok := ctx.Deadline(); ok && !d.Equal(p) {
						t.Fatal("extended parent")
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
				}}
				c, err := newEvaluationClient(t, newTransport(t), sdk)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = c.EvaluateAccess(nil, req); !errors.Is(err, dictionary.ErrGRPCAuthRequestContextRequired) {
					t.Fatal(err)
				}
				if _, err = c.EvaluateAccess(ctx, nil); !errors.Is(err, dictionary.ErrEvaluateAccessRequestRequired) {
					t.Fatal(err)
				}
				if calls != 0 {
					t.Fatal("guard dispatch")
				}
				out, err := c.EvaluateAccess(ctx, req)
				switch mode {
				case "success":
					if err != nil || out != result {
						t.Fatal(out, err)
					}
				case "nil":
					if !errors.Is(err, dictionary.ErrEvaluateAccessResponseRequired) {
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
					t.Fatal("call or cleanup", calls)
				}
			})
		})
	}
}
func evaluationClientConstructors(t *testing.T) {
	transport := newTransport(t)
	for index, want := range []error{dictionary.ErrGRPCAuthTransportRequired, dictionary.ErrGRPCAuthServiceRequired, dictionary.ErrGRPCProfileServiceRequired, dictionary.ErrGRPCPasswordServiceRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrSessionDependencyRequired, dictionary.ErrUserDetailServiceRequired, dictionary.ErrUserStatusServiceRequired, dictionary.ErrUserProfileServiceRequired, dictionary.ErrUserCreationServiceRequired, dictionary.ErrRoleCatalogServiceRequired, dictionary.ErrUserRoleManagementServiceRequired, dictionary.ErrApplicationCatalogServiceRequired, dictionary.ErrUserApplicationAccessServiceRequired, dictionary.ErrApplicationAccessServiceRequired, dictionary.ErrPermissionCatalogServiceRequired, dictionary.ErrRoleCreationServiceRequired, dictionary.ErrRoleUpdateServiceRequired, dictionary.ErrRoleStatusServiceRequired, dictionary.ErrRolePermissionReplacementServiceRequired, dictionary.ErrEffectivePermissionsServiceRequired, dictionary.ErrAuditLogServiceRequired, dictionary.ErrAccessEvaluationServiceRequired} {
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
		var effective authservice.EffectivePermissionsService = &mocks.EffectivePermissionsService{}
		if index <= 21 {
			effective = nil
		}
		var audit authservice.AuditLogService = &mocks.AuditLogService{}
		if index <= 22 {
			audit = nil
		}
		if _, err := authservice.NewWithAccessEvaluationService(tr, s, p, pw, session, self, admin, detail, status, userProfile, creation, roles, assignments, applications, reads, commands, permissions, creator, updater, roleStatus, replacement, effective, audit, nil); !errors.Is(err, want) {
			t.Fatal(index, err, want)
		}
	}
}
