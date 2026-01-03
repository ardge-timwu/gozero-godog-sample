package bdd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/assert"
	"github.com/zeromicro/go-zero/rest"

	"user-service/internal/config"
	"user-service/internal/handler"
	"user-service/internal/svc"
)

type APITestSuite struct {
	server     *httptest.Server
	lastResp   *http.Response
	lastBody   []byte
	createdIDs []int64
}

func TestFeatures(t *testing.T) {
	suite := &APITestSuite{}

	opts := godog.Options{
		Format:   "pretty",
		Paths:    []string{"../../features"},
		TestingT: t,
	}

	status := godog.TestSuite{
		Name:                "User Management",
		ScenarioInitializer: suite.InitializeScenario,
		Options:             &opts,
	}.Run()

	if status == 2 {
		t.SkipNow()
	}
	if status != 0 {
		t.Fatalf("zero status code expected, %d received", status)
	}
}

func (api *APITestSuite) InitializeScenario(ctx *godog.ScenarioContext) {
	// Setup server before each scenario
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		api.setupTestServer()
		api.createdIDs = []int64{}
		return ctx, nil
	})

	ctx.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		if api.server != nil {
			api.server.Close()
		}
		return ctx, nil
	})

	// Register step definitions
	ctx.Step(`^the user service is running$`, api.theUserServiceIsRunning)
	ctx.Step(`^I send a POST request to "([^"]*)" with:$`, api.iSendAPostRequestToWith)
	ctx.Step(`^I send a GET request to "([^"]*)"$`, api.iSendAGetRequestTo)
	ctx.Step(`^I send a PUT request to "([^"]*)" with:$`, api.iSendAPutRequestToWith)
	ctx.Step(`^I send a DELETE request to "([^"]*)"$`, api.iSendADeleteRequestTo)
	ctx.Step(`^the response status should be (\d+)$`, api.theResponseStatusShouldBe)
	ctx.Step(`^the response should contain:$`, api.theResponseShouldContain)
	ctx.Step(`^the response should contain error "([^"]*)"$`, api.theResponseShouldContainError)
	ctx.Step(`^a user exists with:$`, api.aUserExistsWith)
}

func (api *APITestSuite) setupTestServer() {
	c := config.Config{}
	c.RestConf.Host = "0.0.0.0"
	c.RestConf.Port = 0

	server := rest.MustNewServer(c.RestConf)
	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	api.server = httptest.NewServer(server)
}

func (api *APITestSuite) theUserServiceIsRunning() error {
	if api.server == nil {
		return fmt.Errorf("user service is not running")
	}
	return nil
}

func (api *APITestSuite) iSendAPostRequestToWith(endpoint string, requestBody *godog.DocString) error {
	return api.sendRequest("POST", endpoint, requestBody.Content)
}

func (api *APITestSuite) iSendAGetRequestTo(endpoint string) error {
	return api.sendRequest("GET", endpoint, "")
}

func (api *APITestSuite) iSendAPutRequestToWith(endpoint string, requestBody *godog.DocString) error {
	return api.sendRequest("PUT", endpoint, requestBody.Content)
}

func (api *APITestSuite) iSendADeleteRequestTo(endpoint string) error {
	return api.sendRequest("DELETE", endpoint, "")
}

func (api *APITestSuite) sendRequest(method, endpoint, body string) error {
	url := api.server.URL + endpoint

	var reqBody io.Reader
	if body != "" {
		reqBody = bytes.NewReader([]byte(body))
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return err
	}

	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	api.lastResp = resp
	api.lastBody, err = io.ReadAll(resp.Body)
	resp.Body.Close()

	return err
}

func (api *APITestSuite) theResponseStatusShouldBe(expectedStatus int) error {
	if api.lastResp.StatusCode != expectedStatus {
		return fmt.Errorf("expected status %d, got %d. Response body: %s",
			expectedStatus, api.lastResp.StatusCode, string(api.lastBody))
	}
	return nil
}

// extractAndTrackIDFromResponse extracts the user ID from a response and adds it to the tracked IDs.
// This is used to keep track of dynamically created user IDs during test execution.
func (api *APITestSuite) extractAndTrackIDFromResponse(responseData interface{}) {
	responseMap, ok := responseData.(map[string]interface{})
	if !ok {
		return // Not a map, nothing to extract
	}

	id, exists := responseMap["id"]
	if !exists {
		return // No ID field
	}

	idFloat, ok := id.(float64)
	if !ok {
		return // ID is not a number
	}

	api.createdIDs = append(api.createdIDs, int64(idFloat))
}

// synchronizeDynamicID copies the actual ID to the expected map for comparison.
// This allows tests to verify response structure without hard-coding dynamic IDs.
func (api *APITestSuite) synchronizeDynamicID(expected, actual interface{}) {
	expectedMap, okExp := expected.(map[string]interface{})
	actualMap, okAct := actual.(map[string]interface{})

	if !okExp || !okAct {
		return // Both must be maps
	}

	id, exists := actualMap["id"]
	if !exists {
		return // No dynamic ID to sync
	}

	// Copy the actual ID to expected for comparison
	expectedMap["id"] = id
}

func (api *APITestSuite) theResponseShouldContain(expectedBody *godog.DocString) error {
	var expected, actual interface{}

	// Parse expected JSON
	if err := json.Unmarshal([]byte(expectedBody.Content), &expected); err != nil {
		return fmt.Errorf("failed to parse expected JSON: %v", err)
	}

	// Parse actual response JSON
	if err := json.Unmarshal(api.lastBody, &actual); err != nil {
		return fmt.Errorf("failed to parse actual JSON: %v", err)
	}

	// Handle dynamic IDs: synchronize expected with actual, then track the ID
	api.synchronizeDynamicID(expected, actual)
	api.extractAndTrackIDFromResponse(actual)

	// Serialize both for comparison
	expectedJSON, err := json.Marshal(expected)
	if err != nil {
		return fmt.Errorf("failed to marshal expected JSON: %v", err)
	}

	actualJSON, err := json.Marshal(actual)
	if err != nil {
		return fmt.Errorf("failed to marshal actual JSON: %v", err)
	}

	// Compare JSON equivalence
	if !assert.JSONEq(&testing.T{}, string(expectedJSON), string(actualJSON)) {
		return fmt.Errorf("expected JSON:\n%s\n\nActual JSON:\n%s",
			string(expectedJSON), string(actualJSON))
	}

	return nil
}

func (api *APITestSuite) theResponseShouldContainError(expectedError string) error {
	bodyStr := string(api.lastBody)
	if !strings.Contains(bodyStr, expectedError) {
		return fmt.Errorf("expected error message '%s' not found in response: %s",
			expectedError, bodyStr)
	}
	return nil
}

func (api *APITestSuite) aUserExistsWith(userData *godog.DocString) error {
	err := api.sendRequest("POST", "/api/users", userData.Content)
	if err != nil {
		return err
	}

	if api.lastResp.StatusCode != 200 {
		return fmt.Errorf("failed to create user: status %d, body: %s",
			api.lastResp.StatusCode, string(api.lastBody))
	}

	// Parse response to get the created user ID
	var response map[string]interface{}
	if err := json.Unmarshal(api.lastBody, &response); err == nil {
		if id, exists := response["id"]; exists {
			if idFloat, ok := id.(float64); ok {
				api.createdIDs = append(api.createdIDs, int64(idFloat))
			}
		}
	}

	return nil
}
