package iam_acceptance_artifacts_test

import (
	"testing"

	scenarios "github.com/siti-nabila/rest-orc/test/integration/iam_acceptance_artifacts/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestIAMAcceptanceArtifacts(t *testing.T) {
	testutils.RunScenarios(t, scenarios.All())
}
