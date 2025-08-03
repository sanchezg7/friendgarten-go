package bdd

import (
	"context"
	"github.com/gin-gonic/gin"
	"testing"

	"github.com/cucumber/godog"
)

// pingCtxKey is the key used to store the available godogs in the context.Context.
type pingCtxKey struct{}

func givenLatestPingEndpoint(ctx context.Context) (context.Context, error) {
	router := gin.Default()
	setupGetLatestPing(router)
	return context.WithValue(ctx, pingCtxKey{}, "latest ping endpoint"), nil
}

func getLatestPing(ctx context.Context) (context.Context, error) {
	return ctx, nil
}

func thenStatusOk(ctx context.Context) (context.Context, error) {
	return ctx, nil
}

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
	sc.Step(`^the latest ping endpoint$`, givenLatestPingEndpoint)
	sc.Step(`^get latest ping$`, getLatestPing)
	sc.Step(`^then status Ok$`, thenStatusOk)
}
