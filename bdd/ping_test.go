package main

import (
	"testing"

	"github.com/cucumber/godog"
)

// pingCtxKey is the key used to store the available godogs in the context.Context.
type pingCtxKey struct{}

func TestPing(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: InitScenarioPing,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"features/ping"},
			TestingT: t, // Testing instance that will run subtests.
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run feature tests")
	}
}

func InitScenarioPing(sc *godog.ScenarioContext) {
	sc.Step(`^there are (\d+) godogs$`, thereAreGodogs)
	sc.Step(`^I eat (\d+)$`, iEat)
	sc.Step(`^there should be (\d+) remaining$`, thereShouldBeRemaining)
}
