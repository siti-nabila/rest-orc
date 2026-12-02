package authservice_test

import (
	"testing"

	scenarios "github.com/siti-nabila/rest-orc/test/features/audit/gateway/authservice/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAuditGateway(t *testing.T) { testutils.RunScenarios(t, scenarios.All()) }
