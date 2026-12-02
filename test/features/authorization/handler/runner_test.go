package handler_test

import (
	"testing"

	"github.com/siti-nabila/rest-orc/test/features/authorization/handler/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestAccessEvaluationHandler(t *testing.T) { testutils.RunScenarios(t, test_scenarios.All()) }
