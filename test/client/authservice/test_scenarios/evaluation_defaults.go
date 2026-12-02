package test_scenarios

import (
	"context"
	"testing"

	applicationv1 "github.com/siti-nabila/api-contracts/pb/application/v1"
	auditv1 "github.com/siti-nabila/api-contracts/pb/audit/v1"
	authorizationv1 "github.com/siti-nabila/api-contracts/pb/authorization/v1"
	permissionv1 "github.com/siti-nabila/api-contracts/pb/permission/v1"
	rolev1 "github.com/siti-nabila/api-contracts/pb/role/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	"github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	grpcfixtures "github.com/siti-nabila/rest-orc/test/client/grpcclient/fixtures"
	"google.golang.org/grpc"
)

func evaluationConstructorDefaults(t *testing.T) {
	calls := 0
	tr, err := grpcclient.New(grpcfixtures.ValidConfig(), grpc.WithUnaryInterceptor(func(ctx context.Context, method string, request, reply any, _ *grpc.ClientConn, _ grpc.UnaryInvoker, _ ...grpc.CallOption) error {
		calls++
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("unbounded default")
		}
		if method != authorizationv1.AuthorizationService_EvaluateAccess_FullMethodName || request.(*authorizationv1.EvaluateAccessRequest).ApplicationCode != "clm" {
			t.Fatal(method, request)
		}
		reply.(*authorizationv1.EvaluateAccessResponse).UserId = 17
		return nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tr.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, tc := range []struct {
		name       string
		makeClient func() (*authservice.Client, error)
	}{
		{"New", func() (*authservice.Client, error) { return authservice.New(tr) }},
		{"NewWithService", func() (*authservice.Client, error) { return authservice.NewWithService(tr, failByDefaultService(t)) }},
		{"NewWithServices", func() (*authservice.Client, error) {
			return authservice.NewWithServices(tr, failByDefaultService(t), &mocks.ProfileService{})
		}},
		{"NewWithPasswordService", func() (*authservice.Client, error) {
			return authservice.NewWithPasswordService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{})
		}},
		{"NewWithSessionService", func() (*authservice.Client, error) {
			return authservice.NewWithSessionService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{})
		}},
		{"NewWithSelfSessionService", func() (*authservice.Client, error) {
			return authservice.NewWithSelfSessionService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{})
		}},
		{"NewWithAdminSessionService", func() (*authservice.Client, error) {
			return authservice.NewWithAdminSessionService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{})
		}},
		{"NewWithUserDetailService", func() (*authservice.Client, error) {
			return authservice.NewWithUserDetailService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{})
		}},
		{"NewWithUserStatusService", func() (*authservice.Client, error) {
			return authservice.NewWithUserStatusService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{})
		}},
		{"NewWithUserProfileService", func() (*authservice.Client, error) {
			return authservice.NewWithUserProfileService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{})
		}},
		{"NewWithUserCreationService", func() (*authservice.Client, error) {
			return authservice.NewWithUserCreationService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{})
		}},
		{"NewWithRoleCatalogService", func() (*authservice.Client, error) {
			return authservice.NewWithRoleCatalogService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{})
		}},
		{"NewWithUserRoleManagementService", func() (*authservice.Client, error) {
			return authservice.NewWithUserRoleManagementService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{})
		}},
		{"NewWithApplicationCatalogService", func() (*authservice.Client, error) {
			return authservice.NewWithApplicationCatalogService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{})
		}},
		{"NewWithApplicationAccessServices", func() (*authservice.Client, error) {
			return authservice.NewWithApplicationAccessServices(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{})
		}},
		{"NewWithPermissionCatalogService", func() (*authservice.Client, error) {
			return authservice.NewWithPermissionCatalogService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{})
		}},
		{"NewWithRoleCreationService", func() (*authservice.Client, error) {
			return authservice.NewWithRoleCreationService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{})
		}},
		{"NewWithRoleUpdateService", func() (*authservice.Client, error) {
			return authservice.NewWithRoleUpdateService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{})
		}},
		{"NewWithRoleStatusService", func() (*authservice.Client, error) {
			return authservice.NewWithRoleStatusService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{})
		}},
		{"NewWithRolePermissionReplacementService", func() (*authservice.Client, error) {
			return authservice.NewWithRolePermissionReplacementService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{}, &mocks.RolePermissionReplacementService{})
		}},
		{"NewWithEffectivePermissionsService", func() (*authservice.Client, error) {
			return authservice.NewWithEffectivePermissionsService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{}, &mocks.RolePermissionReplacementService{}, &mocks.EffectivePermissionsService{})
		}},
		{"NewWithAuditLogService", func() (*authservice.Client, error) {
			return authservice.NewWithAuditLogService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{}, &mocks.RolePermissionReplacementService{}, &mocks.EffectivePermissionsService{}, &mocks.AuditLogService{})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := tc.makeClient()
			if err != nil {
				t.Fatal(err)
			}
			before := calls
			out, err := client.EvaluateAccess(requestContext(), &authorizationv1.EvaluateAccessRequest{ApplicationCode: "clm", PermissionCode: "clm.document.read"})
			if err != nil || out.UserId != 17 || calls != before+1 {
				t.Fatal(out, err, calls)
			}

		})
	}
}

func evaluationPreservesInjectedServices(t *testing.T) {
	tr, err := grpcclient.New(grpcfixtures.ValidConfig(), grpc.WithUnaryInterceptor(func(context.Context, string, any, any, *grpc.ClientConn, grpc.UnaryInvoker, ...grpc.CallOption) error {
		t.Error("injected service replaced by generated fallback")
		return errDependency
	}))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := tr.Close(); err != nil {
			t.Error(err)
		}
	})
	calls := map[string]int{}
	applications := &mocks.ApplicationCatalogService{List: func(context.Context, *applicationv1.ListApplicationsRequest) (*applicationv1.ListApplicationsResponse, error) {
		calls["applications"]++
		return nil, errDependency
	}}
	assignments := &mocks.UserRoleManagementService{ListUserRolesFunc: func(context.Context, *userv1.ListUserRolesRequest) (*userv1.ListUserRolesResponse, error) {
		calls["assignments"]++
		return nil, errDependency
	}}
	access := &mocks.ApplicationAccessService{
		Read: func(context.Context, *userv1.ListUserApplicationAccessRequest) (*userv1.ListUserApplicationAccessResponse, error) {
			calls["access read"]++
			return nil, errDependency
		},
		Grant: func(context.Context, *applicationv1.GrantApplicationAccessRequest) (*applicationv1.GrantApplicationAccessResponse, error) {
			calls["access grant"]++
			return nil, errDependency
		},
		Revoke: func(context.Context, *applicationv1.RevokeApplicationAccessRequest) (*applicationv1.RevokeApplicationAccessResponse, error) {
			calls["access revoke"]++
			return nil, errDependency
		},
	}
	permissions := &mocks.PermissionCatalogService{List: func(context.Context, *permissionv1.ListPermissionsRequest) (*permissionv1.ListPermissionsResponse, error) {
		calls["permissions"]++
		return nil, errDependency
	}}
	roles := &mocks.RoleCatalogService{List: func(context.Context, *rolev1.ListRolesRequest) (*rolev1.ListRolesResponse, error) {
		calls["roles"]++
		return nil, errDependency
	}}
	creator := &mocks.RoleCreationService{Create: func(context.Context, *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
		calls["creation"]++
		return nil, errDependency
	}}
	updater := &mocks.RoleUpdateService{Update: func(context.Context, *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
		calls["update"]++
		return nil, errDependency
	}}
	replacer := &mocks.RolePermissionReplacementService{Replace: func(context.Context, *rolev1.ReplaceRolePermissionsRequest) (*rolev1.ReplaceRolePermissionsResponse, error) {
		calls["replacement"]++
		return nil, errDependency
	}}
	c, err := authservice.NewWithAccessEvaluationService(tr, failByDefaultService(t), &mocks.ProfileService{}, &mocks.PasswordService{}, &mocks.SessionService{}, &mocks.SelfSessionService{}, &mocks.AdminSessionService{}, &mocks.UserDetailService{}, &mocks.UserStatusService{}, &mocks.UserProfileService{}, &mocks.UserCreationService{}, roles, assignments, applications, access, access, permissions, creator, updater, &mocks.RoleStatusService{Change: func(context.Context, *rolev1.ChangeRoleStatusRequest) (*rolev1.ChangeRoleStatusResponse, error) {
		calls["old status"]++
		return nil, errDependency
	}}, replacer, &mocks.EffectivePermissionsService{Self: func(context.Context, *userv1.GetMyEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
		calls["self"]++
		return nil, errDependency
	}, Target: func(context.Context, *userv1.GetUserEffectivePermissionsRequest) (*userv1.GetEffectivePermissionsResponse, error) {
		calls["target"]++
		return nil, errDependency
	}}, &mocks.AuditLogService{List: func(context.Context, *auditv1.ListAuditLogsRequest) (*auditv1.ListAuditLogsResponse, error) {
		calls["audit"]++
		return nil, errDependency
	}}, &mocks.AccessEvaluationService{Evaluate: func(context.Context, *authorizationv1.EvaluateAccessRequest) (*authorizationv1.EvaluateAccessResponse, error) {
		calls["evaluation"]++
		return nil, errDependency
	}})
	if err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"evaluation": func() error {
			_, e := c.EvaluateAccess(requestContext(), &authorizationv1.EvaluateAccessRequest{})
			return e
		},
		"audit": func() error { _, err := c.ListAuditLogs(requestContext(), &auditv1.ListAuditLogsRequest{}); return err },
		"self": func() error {
			_, err := c.GetMyEffectivePermissions(requestContext(), &userv1.GetMyEffectivePermissionsRequest{})
			return err
		},
		"target": func() error {
			_, err := c.GetUserEffectivePermissions(requestContext(), &userv1.GetUserEffectivePermissionsRequest{})
			return err
		},
		"replacement": func() error {
			_, err := c.ReplaceRolePermissions(requestContext(), &rolev1.ReplaceRolePermissionsRequest{})
			return err
		},
		"old status": func() error {
			_, err := c.ChangeRoleStatus(requestContext(), &rolev1.ChangeRoleStatusRequest{})
			return err
		},
		"update":   func() error { _, err := c.UpdateRole(requestContext(), &rolev1.UpdateRoleRequest{}); return err },
		"roles":    func() error { _, err := c.ListRoles(requestContext(), &rolev1.ListRolesRequest{}); return err },
		"creation": func() error { _, err := c.CreateRole(requestContext(), &rolev1.CreateRoleRequest{}); return err },
		"applications": func() error {
			_, e := c.ListApplications(requestContext(), &applicationv1.ListApplicationsRequest{})
			return e
		},
		"assignments": func() error { _, e := c.ListUserRoles(requestContext(), &userv1.ListUserRolesRequest{}); return e },
		"access read": func() error {
			_, e := c.ListUserApplicationAccess(requestContext(), &userv1.ListUserApplicationAccessRequest{})
			return e
		},
		"access grant": func() error {
			_, e := c.GrantApplicationAccess(requestContext(), &applicationv1.GrantApplicationAccessRequest{})
			return e
		},
		"access revoke": func() error {
			_, e := c.RevokeApplicationAccess(requestContext(), &applicationv1.RevokeApplicationAccessRequest{})
			return e
		},
		"permissions": func() error {
			_, e := c.ListPermissions(requestContext(), &permissionv1.ListPermissionsRequest{})
			return e
		},
	} {
		if err := call(); err != errDependency || calls[name] != 1 {
			t.Fatal(name, err, calls)
		}
	}
}
