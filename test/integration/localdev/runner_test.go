package localdev_test

import (
	"os"
	"os/signal"
	"syscall"
	"testing"

	scenarios "github.com/siti-nabila/rest-orc/test/integration/localdev/test_scenarios"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func TestMain(m *testing.M) {
	switch os.Getenv("REST_ORC_LOCAL_TEST_CHILD") {
	case "fail":
		os.Exit(7)
	case "wait":
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGTERM, os.Interrupt)
		<-signals
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestLocalDevelopment(t *testing.T) {
	testutils.RunScenarios(t, scenarios.All())
}
