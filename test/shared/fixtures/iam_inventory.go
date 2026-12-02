package fixtures

// IAMOperation is an explicit consumer-contract expectation, not a route scrape.
type IAMOperation struct {
	ID       string
	Method   string
	Path     string
	RPC      string
	Kind     string
	Spec     string
	Source   string
	Scenario string
}

func IAMOperations() []IAMOperation {
	return []IAMOperation{
		{"register", "POST", "/api/v1/users/create", "/user.v1.UserService/Register", "business", "openspec/specs/auth-session-lifecycle/spec.md", "internal/features/auth/handler/auth_handler.go", "test/integration/authservice/test_scenarios/http.go"},
		{"login", "POST", "/api/v1/users/login", "/user.v1.UserService/Login", "business", "openspec/specs/auth-session-lifecycle/spec.md", "internal/features/auth/handler/auth_handler.go", "test/integration/authservice/test_scenarios/http.go"},
		{"me", "GET", "/api/v1/me", "/user.v1.UserService/Me", "business", "openspec/specs/me-profile/spec.md", "internal/features/auth/handler/auth_handler.go", "test/integration/authservice/test_scenarios/me.go"},
		{"password", "POST", "/api/v1/me/password", "/auth.v1.AuthService/ChangePassword", "business", "openspec/specs/my-password-change/spec.md", "internal/features/auth/handler/auth_handler.go", "test/integration/authservice/test_scenarios/password.go"},
		{"refresh", "POST", "/api/v1/auth/refresh", "/auth.v1.AuthService/RefreshSession", "business", "openspec/specs/auth-session-lifecycle/spec.md", "internal/features/auth/handler/session_handler.go", "test/integration/authservice/test_scenarios/session.go"},
		{"logout", "POST", "/api/v1/auth/logout", "/auth.v1.AuthService/Logout", "business", "openspec/specs/auth-session-lifecycle/spec.md", "internal/features/auth/handler/session_handler.go", "test/integration/authservice/test_scenarios/session.go"},
		{"csrf", "GET", "/api/v1/auth/csrf", "-", "local", "openspec/specs/auth-session-lifecycle/spec.md", "internal/features/auth/handler/session_handler.go", "test/integration/authservice/test_scenarios/session.go"},
		{"my-sessions", "GET", "/api/v1/me/sessions", "/session.v1.SessionService/ListMySessions", "business", "openspec/specs/my-session-management/spec.md", "internal/features/auth/handler/my_sessions_handler.go", "test/integration/authservice/test_scenarios/my_sessions.go"},
		{"my-session-revoke", "DELETE", "/api/v1/me/sessions/:session_id", "/session.v1.SessionService/RevokeMySession", "business", "openspec/specs/my-session-management/spec.md", "internal/features/auth/handler/my_sessions_handler.go", "test/integration/authservice/test_scenarios/my_sessions.go"},
		{"my-sessions-revoke-all", "POST", "/api/v1/me/sessions/revoke-all", "/session.v1.SessionService/RevokeAllMySessions", "business", "openspec/specs/my-session-management/spec.md", "internal/features/auth/handler/my_sessions_handler.go", "test/integration/authservice/test_scenarios/my_sessions.go"},
		{"my-profile", "PATCH", "/api/v1/me/profile", "/profile.v1.ProfileService/UpdateProfile", "business", "openspec/specs/my-profile-update/spec.md", "internal/features/users/handler/users_handler.go", "test/integration/authservice/test_scenarios/profile.go"},
		{"users", "GET", "/api/v1/users", "/user.v1.UserService/ListUsers", "business", "openspec/specs/auth-service-credentials/spec.md", "internal/features/users/handler/users_handler.go", "test/integration/authservice/test_scenarios/http.go"},
		{"user", "GET", "/api/v1/users/:user_id", "/user.v1.UserService/GetUser", "business", "openspec/specs/user-detail/spec.md", "internal/features/users/handler/user_detail_handler.go", "test/integration/authservice/test_scenarios/user_detail.go"},
		{"user-create", "POST", "/api/v1/users", "/user.v1.UserService/CreateUser", "business", "openspec/specs/admin-user-creation/spec.md", "internal/features/users/handler/user_creation_handler.go", "test/integration/authservice/test_scenarios/user_creation.go"},
		{"user-profile", "PATCH", "/api/v1/users/:user_id/profile", "/user.v1.UserService/UpdateUser", "business", "openspec/specs/user-profile-update/spec.md", "internal/features/users/handler/user_profile_handler.go", "test/integration/authservice/test_scenarios/user_profile.go"},
		{"user-status", "PATCH", "/api/v1/users/:user_id/status", "/user.v1.UserService/ChangeUserStatus", "business", "openspec/specs/user-status-management/spec.md", "internal/features/users/handler/user_status_handler.go", "test/integration/authservice/test_scenarios/user_status.go"},
		{"user-sessions", "GET", "/api/v1/users/:user_id/sessions", "/session.v1.SessionService/ListUserSessions", "business", "openspec/specs/admin-session-management/spec.md", "internal/features/users/handler/admin_sessions_handler.go", "test/integration/authservice/test_scenarios/admin_sessions.go"},
		{"user-session-revoke", "DELETE", "/api/v1/users/:user_id/sessions/:session_id", "/session.v1.SessionService/RevokeUserSession", "business", "openspec/specs/admin-session-management/spec.md", "internal/features/users/handler/admin_sessions_handler.go", "test/integration/authservice/test_scenarios/admin_sessions.go"},
		{"user-sessions-revoke-all", "POST", "/api/v1/users/:user_id/sessions/revoke-all", "/session.v1.SessionService/RevokeAllUserSessions", "business", "openspec/specs/admin-session-management/spec.md", "internal/features/users/handler/admin_sessions_handler.go", "test/integration/authservice/test_scenarios/admin_sessions.go"},
		{"user-roles", "GET", "/api/v1/users/:user_id/roles", "/user.v1.UserService/ListUserRoles", "business", "openspec/specs/user-role-management/spec.md", "internal/features/users/handler/user_roles_handler.go", "test/integration/authservice/test_scenarios/user_roles.go"},
		{"user-roles-grant", "POST", "/api/v1/users/:user_id/roles/grant", "/user.v1.UserService/GrantUserRoles", "business", "openspec/specs/user-role-management/spec.md", "internal/features/users/handler/user_roles_handler.go", "test/integration/authservice/test_scenarios/user_roles.go"},
		{"user-roles-revoke", "POST", "/api/v1/users/:user_id/roles/revoke", "/user.v1.UserService/RevokeUserRoles", "business", "openspec/specs/user-role-management/spec.md", "internal/features/users/handler/user_roles_handler.go", "test/integration/authservice/test_scenarios/user_roles.go"},
		{"user-applications", "GET", "/api/v1/users/:user_id/applications", "/user.v1.UserService/ListUserApplicationAccess", "business", "openspec/specs/user-application-access/spec.md", "internal/features/users/handler/user_application_access_handler.go", "test/integration/authservice/test_scenarios/user_application_access.go"},
		{"user-application-grant", "POST", "/api/v1/users/:user_id/applications/:application_code/grant", "/application.v1.ApplicationService/GrantApplicationAccess", "business", "openspec/specs/user-application-access/spec.md", "internal/features/users/handler/user_application_access_handler.go", "test/integration/authservice/test_scenarios/user_application_access.go"},
		{"user-application-revoke", "POST", "/api/v1/users/:user_id/applications/:application_code/revoke", "/application.v1.ApplicationService/RevokeApplicationAccess", "business", "openspec/specs/user-application-access/spec.md", "internal/features/users/handler/user_application_access_handler.go", "test/integration/authservice/test_scenarios/user_application_access.go"},
		{"roles", "GET", "/api/v1/roles", "/role.v1.RoleService/ListRoles", "business", "openspec/specs/role-catalog/spec.md", "internal/features/roles/handler/roles_handler.go", "test/integration/authservice/test_scenarios/role_catalog.go"},
		{"role-options", "GET", "/api/v1/roles/options", "/role.v1.RoleService/ListRoles", "derived", "openspec/specs/role-catalog/spec.md", "internal/features/roles/handler/roles_handler.go", "test/integration/authservice/test_scenarios/role_catalog.go"},
		{"role", "GET", "/api/v1/roles/:role_id", "/role.v1.RoleService/GetRole", "business", "openspec/specs/role-catalog/spec.md", "internal/features/roles/handler/roles_handler.go", "test/integration/authservice/test_scenarios/role_catalog.go"},
		{"role-create", "POST", "/api/v1/roles", "/role.v1.RoleService/CreateRole", "business", "openspec/specs/role-creation/spec.md", "internal/features/roles/handler/role_creation_handler.go", "test/integration/authservice/test_scenarios/role_creation.go"},
		{"role-update", "PATCH", "/api/v1/roles/:role_id", "/role.v1.RoleService/UpdateRole", "business", "openspec/specs/role-update/spec.md", "internal/features/roles/handler/role_update_handler.go", "test/integration/authservice/test_scenarios/role_update.go"},
		{"role-status", "PATCH", "/api/v1/roles/:role_id/status", "/role.v1.RoleService/ChangeRoleStatus", "business", "openspec/specs/role-status-management/spec.md", "internal/features/roles/handler/role_status_handler.go", "test/integration/authservice/test_scenarios/role_status.go"},
		{"role-permissions", "PUT", "/api/v1/roles/:role_id/permissions", "/role.v1.RoleService/ReplaceRolePermissions", "business", "openspec/specs/role-permission-replacement/spec.md", "internal/features/roles/handler/role_permission_replacement_handler.go", "test/integration/authservice/test_scenarios/role_permissions.go"},
		{"applications", "GET", "/api/v1/applications", "/application.v1.ApplicationService/ListApplications", "business", "openspec/specs/application-catalog/spec.md", "internal/features/applications/handler/applications_handler.go", "test/integration/authservice/test_scenarios/application_catalog.go"},
		{"application-options", "GET", "/api/v1/applications/options", "/application.v1.ApplicationService/ListApplications", "derived", "openspec/specs/application-catalog/spec.md", "internal/features/applications/handler/applications_handler.go", "test/integration/authservice/test_scenarios/application_catalog.go"},
		{"permissions", "GET", "/api/v1/permissions", "/permission.v1.PermissionService/ListPermissions", "business", "openspec/specs/permission-catalog/spec.md", "internal/features/permissions/handler/permissions_handler.go", "test/integration/authservice/test_scenarios/permission_catalog.go"},
		{"permission-options", "GET", "/api/v1/permissions/options", "/permission.v1.PermissionService/ListPermissions", "derived", "openspec/specs/permission-catalog/spec.md", "internal/features/permissions/handler/permissions_handler.go", "test/integration/authservice/test_scenarios/permission_catalog.go"},
		{"my-effective", "GET", "/api/v1/me/effective-permissions", "/user.v1.UserService/GetMyEffectivePermissions", "business", "openspec/specs/effective-permissions/spec.md", "internal/features/users/handler/effective_permissions_handler.go", "test/integration/authservice/test_scenarios/effective_permissions.go"},
		{"user-effective", "GET", "/api/v1/users/:user_id/effective-permissions", "/user.v1.UserService/GetUserEffectivePermissions", "business", "openspec/specs/effective-permissions/spec.md", "internal/features/users/handler/effective_permissions_handler.go", "test/integration/authservice/test_scenarios/effective_permissions.go"},
		{"access-evaluation", "GET", "/api/v1/me/access-evaluation", "/authorization.v1.AuthorizationService/EvaluateAccess", "business", "openspec/specs/access-evaluation/spec.md", "internal/features/authorization/handler/evaluation_handler.go", "test/integration/authservice/test_scenarios/evaluation.go"},
		{"audit", "GET", "/api/v1/audit-logs", "/audit.v1.AuditService/ListAuditLogs", "business", "openspec/specs/audit-log-reads/spec.md", "internal/features/audit/handler/audit_handler.go", "test/integration/authservice/test_scenarios/audit.go"},
	}
}
