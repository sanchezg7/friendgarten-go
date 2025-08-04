package test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"testing"
	"thinking-of-u-go/internal/feature/ping"

	"github.com/cucumber/godog"
	"net/http/httptest"
)

// pingCtxKey is the key used to store the available godogs in the context.Context.
type ctxKey string

const contextKey = "test"

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	pingController := ping.NewController()
	pingController.RegisterRoutes(router)
	return router
}

type testContext struct {
	router   *gin.Engine
	response *httptest.ResponseRecorder
}

func givenLatestPingEndpoint(ctx context.Context) (context.Context, error) {
	router := setupTestRouter()

	return context.WithValue(ctx, ctxKey(contextKey), &testContext{router: router, response: httptest.NewRecorder()}), nil
}

func getLatestPing(ctx context.Context) (context.Context, error) {
	tc := ctx.Value(ctxKey(contextKey)).(*testContext)
	req := httptest.NewRequest(http.MethodGet, "/ping/latest", nil)
	tc.router.ServeHTTP(tc.response, req)

	return ctx, nil
}

func thenStatusOk(ctx context.Context) (context.Context, error) {
	tc := ctx.Value(ctxKey(contextKey)).(*testContext)

	if tc.response.Code != http.StatusOK {
		return ctx, fmt.Errorf("expected status code %d but got %d", http.StatusOK, tc.response.Code)
	}

	var response struct {
		Message string `json:"message"`
	}

	if err := json.NewDecoder(tc.response.Body).Decode(&response); err != nil {
		return ctx, fmt.Errorf("failed to decode response: %w", err)
	}

	// Saving for an integration test that requires setup of this. For now, we care only about the status code
	//if response.Message != "Latest notification." {
	//	return ctx, fmt.Errorf("expected message to be 'Latest notification.' but got '%s'", response.Message)
	//}

	return ctx, nil
}

func aCraftedPing() error {
	return godog.ErrPending
}

func aScheduledPing() error {
	return godog.ErrPending
}

func pingProcessTimeRecorded() error {
	return godog.ErrPending
}

func pingScheduleRecordIsCreated() error {
	return godog.ErrPending
}

func processPing() error {
	return godog.ErrPending
}

func schedulePing() error {
	return godog.ErrPending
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
	sc.Step(`^a crafted ping$`, aCraftedPing)
	sc.Step(`^a scheduled ping$`, aScheduledPing)
	sc.Step(`^ping process time recorded$`, pingProcessTimeRecorded)
	sc.Step(`^ping schedule record is created$`, pingScheduleRecordIsCreated)
	sc.Step(`^process ping$`, processPing)
	sc.Step(`^schedule ping$`, schedulePing)
	sc.Step(`^the latest ping endpoint$`, givenLatestPingEndpoint)
	sc.Step(`^get latest ping$`, getLatestPing)
	sc.Step(`^then status Ok$`, thenStatusOk)
}
