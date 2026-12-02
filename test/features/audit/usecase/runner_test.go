package usecase_test

import (
	"testing"

	"github.com/siti-nabila/rest-orc/test/features/audit/usecase/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAuditList(t *testing.T) { testutils.RunScenarios(t, test_scenarios.All()) }
