package fixtures

import (
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	requestauth "github.com/siti-nabila/rest-orc/internal/auth"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	applicationsgateway "github.com/siti-nabila/rest-orc/internal/features/applications/gateway/authservice"
	applicationshandler "github.com/siti-nabila/rest-orc/internal/features/applications/handler"
	applicationsusecase "github.com/siti-nabila/rest-orc/internal/features/applications/usecase"
	auditgateway "github.com/siti-nabila/rest-orc/internal/features/audit/gateway/authservice"
	audithandler "github.com/siti-nabila/rest-orc/internal/features/audit/handler"
	auditusecase "github.com/siti-nabila/rest-orc/internal/features/audit/usecase"
	authgateway "github.com/siti-nabila/rest-orc/internal/features/auth/gateway/authservice"
	authhandler "github.com/siti-nabila/rest-orc/internal/features/auth/handler"
	authusecase "github.com/siti-nabila/rest-orc/internal/features/auth/usecase"
	authorizationgateway "github.com/siti-nabila/rest-orc/internal/features/authorization/gateway/authservice"
	authorizationhandler "github.com/siti-nabila/rest-orc/internal/features/authorization/handler"
	authorizationusecase "github.com/siti-nabila/rest-orc/internal/features/authorization/usecase"
	permissionsgateway "github.com/siti-nabila/rest-orc/internal/features/permissions/gateway/authservice"
	permissionshandler "github.com/siti-nabila/rest-orc/internal/features/permissions/handler"
	permissionsusecase "github.com/siti-nabila/rest-orc/internal/features/permissions/usecase"
	rolesgateway "github.com/siti-nabila/rest-orc/internal/features/roles/gateway/authservice"
	roleshandler "github.com/siti-nabila/rest-orc/internal/features/roles/handler"
	rolesusecase "github.com/siti-nabila/rest-orc/internal/features/roles/usecase"
	usersgateway "github.com/siti-nabila/rest-orc/internal/features/users/gateway/authservice"
	usershandler "github.com/siti-nabila/rest-orc/internal/features/users/handler"
	usersusecase "github.com/siti-nabila/rest-orc/internal/features/users/usecase"
	authmiddleware "github.com/siti-nabila/rest-orc/internal/middleware/auth"
	"github.com/siti-nabila/rest-orc/internal/middleware/browsercors"
	localemiddleware "github.com/siti-nabila/rest-orc/internal/middleware/locale"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

// NewApp shares auth and users HTTP pipelines between fake-service and TLS wire tests.
func NewApp(t *testing.T, authClient *authservice.Client, before ...fiber.Handler) *fiber.App {
	t.Helper()
	authenticator, err := requestauth.NewAuthenticator(authClient)
	if err != nil {
		t.Fatalf("NewAuthenticator() error = %v", err)
	}
	authentication, err := authmiddleware.New(authenticator)
	if err != nil {
		t.Fatalf("auth middleware New() error = %v", err)
	}
	gateway, err := usersgateway.New(authClient)
	if err != nil {
		t.Fatalf("users gateway New() error = %v", err)
	}
	listUsers, err := usersusecase.NewList(gateway)
	if err != nil {
		t.Fatalf("NewList() error = %v", err)
	}
	authGateway, err := authgateway.New(authClient)
	if err != nil {
		t.Fatal(err)
	}
	register, err := authusecase.NewRegister(authGateway)
	if err != nil {
		t.Fatal(err)
	}
	login, err := authusecase.NewLogin(authGateway)
	if err != nil {
		t.Fatal(err)
	}
	// Avoid fasthttp's process-wide date ticker inside a synctest bubble.
	app, writer := testutils.NewHTTPApp(fiber.Config{DisableDefaultDate: true})
	for _, middleware := range before {
		app.Use(middleware)
	}
	profileGateway, err := usersgateway.NewProfile(authClient)
	if err != nil {
		t.Fatal(err)
	}
	updateProfile, err := usersusecase.NewUpdateProfile(profileGateway)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := usershandler.New(listUsers, updateProfile, writer)
	if err != nil {
		t.Fatalf("users HTTP New() error = %v", err)
	}
	browser := NewBrowserPolicy(t)
	v1 := app.Group("/api/v1", authhandler.LifecycleNoStore("/api/v1"), browsercors.New(BrowserConfig().AllowedOrigins), localemiddleware.Handle)
	passwordGateway, err := authgateway.NewPassword(authClient)
	if err != nil {
		t.Fatal(err)
	}
	changePassword, err := authusecase.NewChangePassword(passwordGateway)
	if err != nil {
		t.Fatal(err)
	}
	authHandler, err := authhandler.New(register, login, changePassword, writer, browser)
	if err != nil {
		t.Fatalf("auth HTTP New() error = %v", err)
	}
	sessionGateway, err := authgateway.NewSession(authClient)
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := authusecase.NewRefresh(sessionGateway)
	if err != nil {
		t.Fatal(err)
	}
	logout, err := authusecase.NewLogout(sessionGateway)
	if err != nil {
		t.Fatal(err)
	}
	sessionHandler, err := authhandler.NewSession(refresh, logout, writer, browser)
	if err != nil {
		t.Fatal(err)
	}
	sessionHandler.RegisterRoutes(v1.Group(authhandler.SessionRoute))
	authHandler.RegisterPublicRoutes(v1.Group(authhandler.Route))
	meRoutes := v1.Group(authhandler.MeRoute, authentication.Handle)
	authHandler.RegisterAuthenticatedRoutes(meRoutes)
	myGateway, err := authgateway.NewMySessions(authClient)
	if err != nil {
		t.Fatal(err)
	}
	myList, err := authusecase.NewListMySessions(myGateway)
	if err != nil {
		t.Fatal(err)
	}
	myRevoke, err := authusecase.NewRevokeMySession(myGateway)
	if err != nil {
		t.Fatal(err)
	}
	myAll, err := authusecase.NewRevokeAllMySessions(myGateway)
	if err != nil {
		t.Fatal(err)
	}
	myHandler, err := authhandler.NewMySessions(myList, myRevoke, myAll, writer, browser)
	if err != nil {
		t.Fatal(err)
	}
	myHandler.RegisterRoutes(meRoutes)
	handler.RegisterAuthenticatedRoutes(meRoutes)
	effectiveGateway, err := usersgateway.NewEffectivePermissions(authClient)
	if err != nil {
		t.Fatal(err)
	}
	effectiveSelf, err := usersusecase.NewGetMyEffectivePermissions(effectiveGateway)
	if err != nil {
		t.Fatal(err)
	}
	effectiveTarget, err := usersusecase.NewGetUserEffectivePermissions(effectiveGateway)
	if err != nil {
		t.Fatal(err)
	}
	effectiveHandler, err := usershandler.NewEffectivePermissions(effectiveSelf, effectiveTarget, writer)
	if err != nil {
		t.Fatal(err)
	}
	evaluationGateway, err := authorizationgateway.New(authClient)
	if err != nil {
		t.Fatal(err)
	}
	evaluate, err := authorizationusecase.NewEvaluate(evaluationGateway)
	if err != nil {
		t.Fatal(err)
	}
	evaluationHandler, err := authorizationhandler.New(evaluate, writer)
	if err != nil {
		t.Fatal(err)
	}
	evaluationHandler.RegisterRoutes(meRoutes)
	effectiveHandler.RegisterSelfRoutes(meRoutes)
	effectiveHandler.RegisterTargetRoutes(v1, authentication.Handle)

	adminGateway, err := usersgateway.NewAdminSessions(authClient)
	if err != nil {
		t.Fatal(err)
	}
	adminList, err := usersusecase.NewListUserSessions(adminGateway)
	if err != nil {
		t.Fatal(err)
	}
	adminRevoke, err := usersusecase.NewRevokeUserSession(adminGateway)
	if err != nil {
		t.Fatal(err)
	}
	adminAll, err := usersusecase.NewRevokeAllUserSessions(adminGateway)
	if err != nil {
		t.Fatal(err)
	}
	adminHandler, err := usershandler.NewAdminSessions(adminList, adminRevoke, adminAll, writer)
	if err != nil {
		t.Fatal(err)
	}
	adminHandler.RegisterRoutes(v1, authentication.Handle)
	detailGateway, err := usersgateway.NewUserDetail(authClient)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := usersusecase.NewGetUser(detailGateway)
	if err != nil {
		t.Fatal(err)
	}
	detailHandler, err := usershandler.NewUserDetail(detail, writer)
	if err != nil {
		t.Fatal(err)
	}
	detailHandler.RegisterRoutes(v1, authentication.Handle)
	statusGateway, err := usersgateway.NewUserStatus(authClient)
	if err != nil {
		t.Fatal(err)
	}
	changeStatus, err := usersusecase.NewChangeUserStatus(statusGateway)
	if err != nil {
		t.Fatal(err)
	}
	statusHandler, err := usershandler.NewUserStatus(changeStatus, writer)
	if err != nil {
		t.Fatal(err)
	}
	statusHandler.RegisterRoutes(v1, authentication.Handle)
	targetProfileGateway, err := usersgateway.NewUserProfile(authClient)
	if err != nil {
		t.Fatal(err)
	}
	targetProfile, err := usersusecase.NewUpdateUserProfile(targetProfileGateway)
	if err != nil {
		t.Fatal(err)
	}
	targetProfileHandler, err := usershandler.NewUserProfile(targetProfile, writer)
	if err != nil {
		t.Fatal(err)
	}
	targetProfileHandler.RegisterRoutes(v1, authentication.Handle)
	creationGateway, err := usersgateway.NewUserCreation(authClient)
	if err != nil {
		t.Fatal(err)
	}
	creation, err := usersusecase.NewCreateUser(creationGateway)
	if err != nil {
		t.Fatal(err)
	}
	creationHandler, err := usershandler.NewUserCreation(creation, writer)
	if err != nil {
		t.Fatal(err)
	}
	creationHandler.RegisterRoutes(v1, authentication.Handle)

	userRoleGateway, err := usersgateway.NewUserRoleManagement(authClient)
	if err != nil {
		t.Fatal(err)
	}
	userRoleList, err := usersusecase.NewListUserRoles(userRoleGateway)
	if err != nil {
		t.Fatal(err)
	}
	userRoleGrant, err := usersusecase.NewGrantUserRoles(userRoleGateway)
	if err != nil {
		t.Fatal(err)
	}
	userRoleRevoke, err := usersusecase.NewRevokeUserRoles(userRoleGateway)
	if err != nil {
		t.Fatal(err)
	}
	userRoleHandler, err := usershandler.NewUserRoleManagement(userRoleList, userRoleGrant, userRoleRevoke, writer)
	if err != nil {
		t.Fatal(err)
	}
	userRoleHandler.RegisterRoutes(v1, authentication.Handle)
	userApplicationAccessGateway, err := usersgateway.NewUserApplicationAccess(authClient)
	if err != nil {
		t.Fatal(err)
	}
	userApplicationAccessList, err := usersusecase.NewListUserApplicationAccess(userApplicationAccessGateway)
	if err != nil {
		t.Fatal(err)
	}
	userApplicationAccessGrant, err := usersusecase.NewGrantApplicationAccess(userApplicationAccessGateway)
	if err != nil {
		t.Fatal(err)
	}
	userApplicationAccessRevoke, err := usersusecase.NewRevokeApplicationAccess(userApplicationAccessGateway)
	if err != nil {
		t.Fatal(err)
	}
	userApplicationAccessHandler, err := usershandler.NewUserApplicationAccess(userApplicationAccessList, userApplicationAccessGrant, userApplicationAccessRevoke, writer)
	if err != nil {
		t.Fatal(err)
	}
	userApplicationAccessHandler.RegisterRoutes(v1, authentication.Handle)
	handler.RegisterListRoutes(v1, authentication.Handle)
	roleGateway, err := rolesgateway.New(authClient)
	if err != nil {
		t.Fatal(err)
	}
	roleList, err := rolesusecase.NewList(roleGateway)
	if err != nil {
		t.Fatal(err)
	}
	roleGet, err := rolesusecase.NewGet(roleGateway)
	if err != nil {
		t.Fatal(err)
	}
	roleHandler, err := roleshandler.New(roleList, roleGet, writer)
	if err != nil {
		t.Fatal(err)
	}
	roleHandler.RegisterRoutes(v1, authentication.Handle)
	creationRoleGateway, err := rolesgateway.NewRoleCreation(authClient)
	if err != nil {
		t.Fatal(err)
	}
	createRole, err := rolesusecase.NewCreateRole(creationRoleGateway)
	if err != nil {
		t.Fatal(err)
	}
	roleCreationHandler, err := roleshandler.NewRoleCreation(createRole, writer)
	if err != nil {
		t.Fatal(err)
	}
	roleCreationHandler.RegisterRoutes(v1, authentication.Handle)
	updateRoleGateway, err := rolesgateway.NewRoleUpdate(authClient)
	if err != nil {
		t.Fatal(err)
	}
	updateRole, err := rolesusecase.NewUpdateRole(updateRoleGateway)
	if err != nil {
		t.Fatal(err)
	}
	roleUpdateHandler, err := roleshandler.NewRoleUpdate(updateRole, writer)
	if err != nil {
		t.Fatal(err)
	}
	roleUpdateHandler.RegisterRoutes(v1, authentication.Handle)
	statusRoleGateway, err := rolesgateway.NewRoleStatus(authClient)
	if err != nil {
		t.Fatal(err)
	}
	changeRoleStatus, err := rolesusecase.NewChangeRoleStatus(statusRoleGateway)
	if err != nil {
		t.Fatal(err)
	}
	roleStatusHandler, err := roleshandler.NewRoleStatus(changeRoleStatus, writer)
	if err != nil {
		t.Fatal(err)
	}
	roleStatusHandler.RegisterRoutes(v1, authentication.Handle)
	replacementGateway, err := rolesgateway.NewRolePermissionReplacement(authClient)
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := rolesusecase.NewReplaceRolePermissions(replacementGateway)
	if err != nil {
		t.Fatal(err)
	}
	replacementHandler, err := roleshandler.NewRolePermissionReplacement(replacement, writer)
	if err != nil {
		t.Fatal(err)
	}
	replacementHandler.RegisterRoutes(v1, authentication.Handle)
	applicationGateway, err := applicationsgateway.New(authClient)
	if err != nil {
		t.Fatal(err)
	}
	applicationList, err := applicationsusecase.NewList(applicationGateway)
	if err != nil {
		t.Fatal(err)
	}
	applicationHandler, err := applicationshandler.New(applicationList, writer)
	if err != nil {
		t.Fatal(err)
	}
	applicationHandler.RegisterRoutes(v1, authentication.Handle)
	permissionGateway, err := permissionsgateway.New(authClient)
	if err != nil {
		t.Fatal(err)
	}
	permissionList, err := permissionsusecase.NewList(permissionGateway)
	if err != nil {
		t.Fatal(err)
	}
	permissionHandler, err := permissionshandler.New(permissionList, writer)
	if err != nil {
		t.Fatal(err)
	}
	permissionHandler.RegisterRoutes(v1, authentication.Handle)
	auditGateway, err := auditgateway.New(authClient)
	if err != nil {
		t.Fatal(err)
	}
	auditList, err := auditusecase.NewList(auditGateway)
	if err != nil {
		t.Fatal(err)
	}
	auditHandler, err := audithandler.New(auditList, writer)
	if err != nil {
		t.Fatal(err)
	}
	auditHandler.RegisterRoutes(v1, authentication.Handle)
	return app
}

func NewBrowserPolicy(t *testing.T) *authhandler.BrowserPolicy {
	t.Helper()
	p, err := authhandler.NewBrowserPolicy(BrowserConfig(), "/api/v1/auth", SessionNow, strings.NewReader(strings.Repeat("n", 1<<20)))
	if err != nil {
		t.Fatal(err)
	}
	return p
}
