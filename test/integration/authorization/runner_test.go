package authorization_test

import (
	"testing"

	"github.com/siti-nabila/rest-orc/test/integration/authorization/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAccessEvaluationHTTP(t *testing.T) { testutils.RunScenarios(t, test_scenarios.All()) }
