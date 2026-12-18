//go:build unit

package aimonitoring

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/newrelic/newrelic-client-go/v2/newrelic"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
	"github.com/newrelic/newrelic-client-go/v2/pkg/testhelpers"
)

func TestAIMonitoringModelProvider(t *testing.T) {
	assert.Equal(t, "model-provider", cmdModelProvider.Name())

	testcobra.CheckCobraMetadata(t, cmdModelProvider)
	testcobra.CheckCobraRequiredFlags(t, cmdModelProvider, []string{})
}

func TestAIMonitoringModelProviderList(t *testing.T) {
	assert.Equal(t, "list", cmdModelProviderList.Name())

	testcobra.CheckCobraMetadata(t, cmdModelProviderList)
	testcobra.CheckCobraRequiredFlags(t, cmdModelProviderList, []string{})
}

func modelProviderPage(nextCursor string, entities ...map[string]interface{}) string {
	return graphQLDataBody(map[string]interface{}{
		"actor": map[string]interface{}{
			"entityManagement": map[string]interface{}{
				"entitySearch": map[string]interface{}{"entities": entities, "nextCursor": nextCursor},
			},
		},
	})
}

func modelProviderEntity(name, scopeType, scopeID string, enabled interface{}) map[string]interface{} {
	return map[string]interface{}{
		"__typename":  "EntityManagementAiProviderConfigEntity",
		"id":          name + "-id",
		"name":        name,
		"description": nil,
		"enabled":     enabled,
		"scope":       map[string]string{"id": scopeID, "type": scopeType},
	}
}

func stubModelProviderPages(t *testing.T, pages ...string) *[][]byte {
	t.Helper()

	var requests [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		requests = append(requests, buf)

		w.Header().Set("Content-Type", "application/json")
		_, writeErr := w.Write([]byte(pages[len(requests)-1]))
		require.NoError(t, writeErr)
	}))
	t.Cleanup(server.Close)

	tc := testhelpers.NewTestConfig(t, server)

	original := client.NRClient
	client.NRClient = &newrelic.NewRelic{AIMonitoring: aimonitoring.New(tc)}
	t.Cleanup(func() { client.NRClient = original })

	return &requests
}

func TestListModelProviders_ReturnsAccountProvidersFromEveryPage(t *testing.T) {
	requests := stubModelProviderPages(t,
		modelProviderPage("cursor-page-2",
			modelProviderEntity("openai", "ACCOUNT", "123", true),
			modelProviderEntity("other-account", "ACCOUNT", "456", true),
			modelProviderEntity("disabled", "ACCOUNT", "123", false),
		),
		modelProviderPage("",
			modelProviderEntity("organization", "ORGANIZATION", "123", true),
			modelProviderEntity("never-toggled", "ACCOUNT", "123", nil),
		),
	)

	got, err := listModelProviders(123)
	require.NoError(t, err)
	assert.Equal(t, []modelProvider{
		{ID: "openai-id", Name: "openai", Enabled: true},
		{ID: "disabled-id", Name: "disabled", Enabled: false},
		{ID: "never-toggled-id", Name: "never-toggled", Enabled: true},
	}, got)

	require.Len(t, *requests, 2)
	assert.Equal(t, modelProviderSearchQuery, requestVariable(t, (*requests)[0], "query"))
	assert.Nil(t, requestVariable(t, (*requests)[0], "cursor"))
	assert.Equal(t, "cursor-page-2", requestVariable(t, (*requests)[1], "cursor"))
}

func TestListModelProviders_NoneFound(t *testing.T) {
	logs := captureLogOutput(t)
	stubNerdGraph(t, http.StatusOK, modelProviderPage("", modelProviderEntity("other-account", "ACCOUNT", "456", true)))

	got, err := listModelProviders(123)
	require.NoError(t, err)
	assert.Equal(t, []modelProvider{}, got)
	assert.Contains(t, logs.String(), "no AI Monitoring model providers were found in account 123")
}

func TestListModelProviders_ErrorPropagates(t *testing.T) {
	stubNerdGraph(t, http.StatusBadRequest, graphQLErrorBody("internal error"))

	got, err := listModelProviders(123)
	assert.ErrorContains(t, err, "failed to list model providers")
	assert.Nil(t, got)
}
