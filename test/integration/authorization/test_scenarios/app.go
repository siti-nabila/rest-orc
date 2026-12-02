package test_scenarios

import (
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/siti-nabila/rest-orc/internal/client/authservice"
	"github.com/siti-nabila/rest-orc/internal/client/grpcclient"
	clientmocks "github.com/siti-nabila/rest-orc/test/client/authservice/mocks"
	grpcfixtures "github.com/siti-nabila/rest-orc/test/client/grpcclient/fixtures"
	shared "github.com/siti-nabila/rest-orc/test/shared/fixtures"
)

func newApp(t *testing.T, user authservice.Service, sdk authservice.AccessEvaluationService, before ...fiber.Handler) *fiber.App {
	t.Helper()
	tr, e := grpcclient.New(grpcfixtures.ValidConfig())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := tr.Close(); e != nil {
			t.Error(e)
		}
	})
	c, e := authservice.NewWithAccessEvaluationService(tr, user, &clientmocks.ProfileService{}, &clientmocks.PasswordService{}, &clientmocks.SessionService{}, &clientmocks.SelfSessionService{}, &clientmocks.AdminSessionService{}, &clientmocks.UserDetailService{}, &clientmocks.UserStatusService{}, &clientmocks.UserProfileService{}, &clientmocks.UserCreationService{}, &clientmocks.RoleCatalogService{}, &clientmocks.UserRoleManagementService{}, &clientmocks.ApplicationCatalogService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.ApplicationAccessService{}, &clientmocks.PermissionCatalogService{}, &clientmocks.RoleCreationService{}, &clientmocks.RoleUpdateService{}, &clientmocks.RoleStatusService{}, &clientmocks.RolePermissionReplacementService{}, &clientmocks.EffectivePermissionsService{}, &clientmocks.AuditLogService{}, sdk)
	if e != nil {
		t.Fatal(e)
	}
	return shared.NewApp(t, c, before...)
}
