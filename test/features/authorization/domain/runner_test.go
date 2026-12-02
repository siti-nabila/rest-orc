package domain_test

import (
	"testing"

	"github.com/siti-nabila/rest-orc/test/features/authorization/domain/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAccessEvaluationDomain(t *testing.T) { testutils.RunScenarios(t, test_scenarios.All()) }
