package iam_contracts_test

import (
	scenarios "github.com/siti-nabila/rest-orc/test/integration/iam_contracts/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
	"testing"
)

func TestIAMContracts(t *testing.T) { testutils.RunScenarios(t, scenarios.All()) }
