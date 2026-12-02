package handler_test

import (
	"testing"

	scenarios "github.com/siti-nabila/rest-orc/test/features/audit/handler/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAuditHandler(t *testing.T) { testutils.RunScenarios(t, scenarios.All()) }
