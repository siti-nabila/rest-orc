package domain_test

import (
	"testing"

	"github.com/siti-nabila/rest-orc/test/features/audit/domain/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAuditDomain(t *testing.T) { testutils.RunScenarios(t, test_scenarios.All()) }
