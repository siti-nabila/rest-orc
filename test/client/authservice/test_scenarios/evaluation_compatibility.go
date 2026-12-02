package test_scenarios

import (
	"context"
	"testing"

	authv1 "github.com/siti-nabila/api-contracts/pb/auth/v1"
	profilev1 "github.com/siti-nabila/api-contracts/pb/profile/v1"
	sessionv1 "github.com/siti-nabila/api-contracts/pb/session/v1"
	userv1 "github.com/siti-nabila/api-contracts/pb/user/v1"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	sharedmocks "github.com/siti-nabila/rest-orc/test/shared/mocks"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

func evaluationPreservesAuthAndUserServices(t *testing.T) {
	calls := map[string]int{}
	user := &sharedmocks.Service{
		MeFunc: func(context.Context, *emptypb.Empty, ...grpc.CallOption) (*userv1.UserData, error) {
			calls["Me"]++
			return nil, errDependency
		},
		ListUsersFunc: func(context.Context, *userv1.ListUsersRequest, ...grpc.CallOption) (*userv1.ListUsersResponse, error) {
			calls["ListUsers"]++
			return nil, errDependency
		},
		RegisterFunc: func(context.Context, *userv1.AuthRequest, ...grpc.CallOption) (*userv1.UserTokenResponse, error) {
			calls["Register"]++
			return nil, errDependency
		},
		LoginFunc: func(context.Context, *userv1.AuthRequest, ...grpc.CallOption) (*userv1.UserTokenResponse, error) {
			calls["Login"]++
			return nil, errDependency
		},
	}
	profile := &mocks.ProfileService{UpdateFunc: func(context.Context, *profilev1.ProfileRequest, ...grpc.CallOption) (*profilev1.ProfileResponse, error) {
		calls["UpdateProfile"]++
		return nil, errDependency
	}}
	password := &mocks.PasswordService{ChangeFunc: func(context.Context, *authv1.ChangePasswordRequest, ...grpc.CallOption) (*authv1.ChangePasswordResponse, error) {
		calls["ChangePassword"]++
		return nil, errDependency
	}}
	session := &mocks.SessionService{RefreshFunc: func(context.Context, *authv1.RefreshSessionRequest, ...grpc.CallOption) (*userv1.UserTokenResponse, error) {
		calls["RefreshSession"]++
		return nil, errDependency
	}}
	self := &mocks.SelfSessionService{List: func(context.Context, *sessionv1.ListMySessionsRequest) (*sessionv1.ListSessionsResponse, error) {
		calls["ListMySessions"]++
		return nil, errDependency
	}}
	admin := &mocks.AdminSessionService{List: func(context.Context, *sessionv1.ListUserSessionsRequest) (*sessionv1.ListSessionsResponse, error) {
		calls["ListUserSessions"]++
		return nil, errDependency
	}}
	detail := &mocks.UserDetailService{Get: func(context.Context, *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
		calls["GetUser"]++
		return nil, errDependency
	}}
	status := &mocks.UserStatusService{Change: func(context.Context, *userv1.ChangeUserStatusRequest) (*userv1.ChangeUserStatusResponse, error) {
		calls["ChangeUserStatus"]++
		return nil, errDependency
	}}
	userProfile := &mocks.UserProfileService{Update: func(context.Context, *userv1.UpdateUserRequest) (*userv1.UpdateUserResponse, error) {
		calls["UpdateUser"]++
		return nil, errDependency
	}}
	creation := &mocks.UserCreationService{Create: func(context.Context, *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
		calls["CreateUser"]++
		return nil, errDependency
	}}
	c, err := authservice.NewWithAccessEvaluationService(newTransport(t), user, profile, password, session, self, admin, detail, status, userProfile, creation, &mocks.RoleCatalogService{}, &mocks.UserRoleManagementService{}, &mocks.ApplicationCatalogService{}, &mocks.ApplicationAccessService{}, &mocks.ApplicationAccessService{}, &mocks.PermissionCatalogService{}, &mocks.RoleCreationService{}, &mocks.RoleUpdateService{}, &mocks.RoleStatusService{}, &mocks.RolePermissionReplacementService{}, &mocks.EffectivePermissionsService{}, &mocks.AuditLogService{}, &mocks.AccessEvaluationService{})
	if err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"Me":             func() error { _, e := c.Me(requestContext()); return e },
		"ListUsers":      func() error { _, e := c.ListUsers(requestContext(), &userv1.ListUsersRequest{}); return e },
		"Register":       func() error { _, e := c.Register(requestContext(), &userv1.AuthRequest{}); return e },
		"Login":          func() error { _, e := c.Login(requestContext(), &userv1.AuthRequest{}); return e },
		"UpdateProfile":  func() error { _, e := c.UpdateProfile(requestContext(), &profilev1.ProfileRequest{}); return e },
		"ChangePassword": func() error { _, e := c.ChangePassword(requestContext(), &authv1.ChangePasswordRequest{}); return e },
		"RefreshSession": func() error { _, e := c.RefreshSession(requestContext(), &authv1.RefreshSessionRequest{}); return e },
		"ListMySessions": func() error { _, e := c.ListMySessions(requestContext(), &sessionv1.ListMySessionsRequest{}); return e },
		"ListUserSessions": func() error {
			_, e := c.ListUserSessions(requestContext(), &sessionv1.ListUserSessionsRequest{})
			return e
		},
		"GetUser": func() error { _, e := c.GetUser(requestContext(), &userv1.GetUserRequest{}); return e },
		"ChangeUserStatus": func() error {
			_, e := c.ChangeUserStatus(requestContext(), &userv1.ChangeUserStatusRequest{})
			return e
		},
		"UpdateUser": func() error { _, e := c.UpdateUser(requestContext(), &userv1.UpdateUserRequest{}); return e },
		"CreateUser": func() error { _, e := c.CreateUser(requestContext(), &userv1.CreateUserRequest{}); return e },
	} {
		if e := call(); e != errDependency || calls[name] != 1 {
			t.Fatal("previous injection lost", name, e, calls)
		}
	}
}
