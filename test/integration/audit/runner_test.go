package audit_test

import (
	"testing"

	scenarios "github.com/siti-nabila/rest-orc/test/integration/audit/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAuditHTTP(t *testing.T) { testutils.RunScenarios(t, scenarios.All()) }
