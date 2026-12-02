package handler_test

import (
	"testing"

	"github.com/siti-nabila/rest-orc/test/features/roles/handler/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestRoleCatalog(t *testing.T) { testutils.RunScenarios(t, test_scenarios.All()) }

func TestRoleCreation(t *testing.T) { testutils.RunScenarios(t, test_scenarios.CreationScenarios()) }

func TestRoleUpdate(t *testing.T) { testutils.RunScenarios(t, test_scenarios.UpdateScenarios()) }

func TestRoleStatus(t *testing.T) { testutils.RunScenarios(t, test_scenarios.StatusScenarios()) }

func TestRolePermissionReplacement(t *testing.T) {
	testutils.RunScenarios(t, test_scenarios.PermissionReplacementScenarios())
}
