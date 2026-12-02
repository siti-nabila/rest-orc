package authservice_test

import (
	"testing"

	"github.com/siti-nabila/rest-orc/test/features/users/gateway/authservice/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestUsersGRPCAuthGateway(t *testing.T) {
	testutils.RunScenarios(t, test_scenarios.All())
}

func TestProfileGateway(t *testing.T) { testutils.RunScenarios(t, test_scenarios.ProfileScenarios()) }

func TestAdminSessions(t *testing.T) {
	testutils.RunScenarios(t, test_scenarios.AdminSessionScenarios())
}

func TestUserDetail(t *testing.T) { testutils.RunScenarios(t, test_scenarios.UserDetailScenarios()) }

func TestEffectivePermissions(t *testing.T) {
	testutils.RunScenarios(t, test_scenarios.EffectivePermissionsScenarios())
}

func TestUserStatus(t *testing.T) { testutils.RunScenarios(t, test_scenarios.UserStatusScenarios()) }

func TestUserProfile(t *testing.T) { testutils.RunScenarios(t, test_scenarios.UserProfileScenarios()) }

func TestUserCreation(t *testing.T) {
	testutils.RunScenarios(t, test_scenarios.UserCreationScenarios())
}

func TestUserRoles(t *testing.T) { testutils.RunScenarios(t, test_scenarios.UserRoleScenarios()) }

func TestUserApplicationAccess(t *testing.T) {
	testutils.RunScenarios(t, test_scenarios.UserApplicationAccessScenarios())
}
