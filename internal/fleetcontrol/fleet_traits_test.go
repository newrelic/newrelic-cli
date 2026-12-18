//go:build unit
// +build unit

package fleetcontrol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-client-go/v2/newrelic"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
	"github.com/newrelic/newrelic-client-go/v2/pkg/testhelpers"
)

const modeMismatchMessage = "Agent Control entity-1, entity-2 capabilities do not match the fleet's Agent Control mode. " +
	"A CONFIG_AGENTS_ONLY fleet requires Agent Control with com.newrelic.k8s_config_only_agents"

// graphQLErrorBody is the flat error shape the public NerdGraph gateway returns.
func graphQLErrorBody(message, errorClass string) string {
	return fmt.Sprintf(`{"errors":[{"message":%q,"extensions":{"classification":"DataFetchingException","errorClass":%q}}]}`,
		message, errorClass)
}

// stubNerdGraph points client.NRClient.FleetControl at a test server that always returns body.
// It returns the raw request bodies it receives.
func stubNerdGraph(t *testing.T, body string) *[][]byte {
	t.Helper()

	var requests [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		requests = append(requests, buf)

		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write([]byte(body))
		require.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	original := client.NRClient
	client.NRClient = &newrelic.NewRelic{FleetControl: fleetcontrol.New(testhelpers.NewTestConfig(t, server))}
	t.Cleanup(func() { client.NRClient = original })

	return &requests
}

// newTestCommand builds a fresh command from a YAML config file, so tests don't share flag state.
func newTestCommand(t *testing.T, configFile string, handler CommandHandler) *cobra.Command {
	t.Helper()

	data, err := configFS.ReadFile("configs/" + configFile)
	require.NoError(t, err)

	var def CommandDefinition
	require.NoError(t, yaml.Unmarshal(data, &def))

	cmd := BuildCommand(def, handler)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd
}

// runCommand runs cmd with args and returns what it printed to stdout and the error it returned.
func runCommand(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()

	r, w, err := os.Pipe()
	require.NoError(t, err)
	originalStdout := os.Stdout
	os.Stdout = w

	cmd.SetArgs(args)
	runErr := cmd.Execute()

	os.Stdout = originalStdout
	require.NoError(t, w.Close())

	var out bytes.Buffer
	_, err = io.Copy(&out, r)
	require.NoError(t, err)

	return out.String(), runErr
}

func requestVariables(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var req struct {
		Variables map[string]interface{} `json:"variables"`
	}
	require.NoError(t, json.Unmarshal(body, &req))
	return req.Variables
}

func TestFleetCreate_SendsTraits(t *testing.T) {
	requests := stubNerdGraph(t, `{"data":{"fleetControlCreateFleet":{"entity":{
		"id":"fleet-1","name":"pcg","managedEntityType":"KUBERNETESCLUSTER",
		"traits":{"agentControlMode":"CONFIG_AGENTS_ONLY","products":["PIPELINE_CONTROL_GATEWAY"]}}}}}`)

	cmd := newTestCommand(t, "fleet_management_create.yaml", handleFleetCreate)
	out, err := runCommand(t, cmd,
		"--name", "pcg",
		"--managed-entity-type", "KUBERNETESCLUSTER",
		"--organization-id", "org-1",
		"--agent-control-mode", "config_agents_only",
		"--products", "pipeline_control_gateway",
	)
	require.NoError(t, err)

	require.Len(t, *requests, 1)
	fleetEntity := requestVariables(t, (*requests)[0])["fleetEntity"].(map[string]interface{})
	assert.Equal(t, map[string]interface{}{
		"agentControlMode": "CONFIG_AGENTS_ONLY",
		"products":         []interface{}{"PIPELINE_CONTROL_GATEWAY"},
	}, fleetEntity["traits"])

	var printed FleetResponseWrapper
	require.NoError(t, json.Unmarshal([]byte(out), &printed))
	assert.Equal(t, "success", printed.Status)
	assert.Equal(t, &FleetTraitsOutput{AgentControlMode: "CONFIG_AGENTS_ONLY", Products: []string{"PIPELINE_CONTROL_GATEWAY"}}, printed.Traits)
}

func TestFleetCreate_RepeatedProductsFlag(t *testing.T) {
	requests := stubNerdGraph(t, `{"data":{"fleetControlCreateFleet":{"entity":{"id":"fleet-1","name":"f"}}}}`)

	cmd := newTestCommand(t, "fleet_management_create.yaml", handleFleetCreate)
	_, err := runCommand(t, cmd,
		"--name", "f",
		"--managed-entity-type", "KUBERNETESCLUSTER",
		"--organization-id", "org-1",
		"--products", "PRODUCT_A",
		"--products", "PRODUCT_B",
	)
	require.NoError(t, err)

	fleetEntity := requestVariables(t, (*requests)[0])["fleetEntity"].(map[string]interface{})
	assert.Equal(t, map[string]interface{}{
		"products": []interface{}{"PRODUCT_A", "PRODUCT_B"},
	}, fleetEntity["traits"], "agentControlMode is left out so the API applies its default")
}

func TestFleetCreate_OmitsTraitsWhenNotSet(t *testing.T) {
	requests := stubNerdGraph(t, `{"data":{"fleetControlCreateFleet":{"entity":{"id":"fleet-1","name":"f"}}}}`)

	cmd := newTestCommand(t, "fleet_management_create.yaml", handleFleetCreate)
	_, err := runCommand(t, cmd,
		"--name", "f",
		"--managed-entity-type", "HOST",
		"--operating-system", "LINUX",
		"--organization-id", "org-1",
	)
	require.NoError(t, err)

	fleetEntity := requestVariables(t, (*requests)[0])["fleetEntity"].(map[string]interface{})
	assert.NotContains(t, fleetEntity, "traits")
}

func TestFleetCreate_RejectsUnknownAgentControlMode(t *testing.T) {
	requests := stubNerdGraph(t, `{}`)

	cmd := newTestCommand(t, "fleet_management_create.yaml", handleFleetCreate)
	_, err := runCommand(t, cmd,
		"--name", "f",
		"--managed-entity-type", "KUBERNETESCLUSTER",
		"--organization-id", "org-1",
		"--agent-control-mode", "FLUXLESS",
	)
	assert.ErrorContains(t, err, "invalid value 'FLUXLESS' for flag --agent-control-mode")
	assert.Empty(t, *requests)
}

func TestFleetCreate_ProductFlagIsDeprecated(t *testing.T) {
	cmd := newTestCommand(t, "fleet_management_create.yaml", handleFleetCreate)

	product := cmd.Flags().Lookup("product")
	require.NotNil(t, product)
	assert.Equal(t, "use --products instead", product.Deprecated)
}

func TestFleetUpdate_HasNoTraitsFlags(t *testing.T) {
	cmd := newTestCommand(t, "fleet_management_update.yaml", handleFleetUpdate)

	for _, name := range []string{"product", "products", "agent-control-mode", "traits"} {
		assert.Nil(t, cmd.Flags().Lookup(name), "fleet update must not have --%s, traits can't change after create", name)
	}
}

func TestFilterFleetEntityFromEntityManagement_Traits(t *testing.T) {
	out := FilterFleetEntityFromEntityManagement(fleetcontrol.EntityManagementFleetEntity{
		ID: "fleet-1",
		Traits: fleetcontrol.EntityManagementFleetTraits{
			AgentControlMode: fleetcontrol.EntityManagementFleetAgentControlModeTypes.FULL_MANAGEMENT,
		},
	}, false)

	assert.Equal(t, &FleetTraitsOutput{AgentControlMode: "FULL_MANAGEMENT", Products: []string{}}, out.Traits,
		"an empty products list is printed as [], not left out")
}

func TestFilterFleetEntityFromEntityManagement_NoTraits(t *testing.T) {
	out := FilterFleetEntityFromEntityManagement(fleetcontrol.EntityManagementFleetEntity{ID: "fleet-1"}, false)
	assert.Nil(t, out.Traits)
}

func TestDeploymentUpdate_ModeMismatchPrintsCodeAndExitsNonZero(t *testing.T) {
	message := `Fleet "pcg" uses the CONFIG_AGENTS_ONLY Agent Control mode. This deployment has operations the mode does not support: NRInfra.`
	stubNerdGraph(t, graphQLErrorBody(message, "AGENT_CONTROL_MODE_MISMATCH"))

	cmd := newTestCommand(t, "fleet_deployment_update.yaml", handleFleetUpdateDeployment)
	out, err := runCommand(t, cmd, "--deployment-id", "dep-1", "--name", "new-name")
	require.Error(t, err, "the command must return the error so the CLI exits non-zero")

	var printed ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(out), &printed))
	assert.Equal(t, "failed", printed.Status)
	assert.Equal(t, "AGENT_CONTROL_MODE_MISMATCH", printed.Code)
	assert.Contains(t, printed.Error, message, "the API message is shown unchanged")
}

func TestMembersAdd_ModeMismatchNamesEntities(t *testing.T) {
	stubNerdGraph(t, graphQLErrorBody(modeMismatchMessage, "AGENT_CONTROL_MODE_MISMATCH"))

	cmd := newTestCommand(t, "fleet_members_add.yaml", handleFleetAddMembers)
	out, _ := runCommand(t, cmd, "--fleet-id", "fleet-1", "--ring", "default", "--entity-ids", "entity-1,entity-2")

	var printed ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(out), &printed))
	assert.Equal(t, "failed", printed.Status)
	assert.Equal(t, "AGENT_CONTROL_MODE_MISMATCH", printed.Code)
	assert.Contains(t, printed.Error, "entity-1, entity-2")
}

func TestConfigurationCreate_AcceptsAnyAgentType(t *testing.T) {
	cmd := newTestCommand(t, "fleet_configuration_create.yaml", handleFleetCreateConfiguration)
	require.NoError(t, cmd.Flags().Set("agent-type", "PipelineControlGatewayConfigMode"))

	var def CommandDefinition
	data, err := configFS.ReadFile("configs/fleet_configuration_create.yaml")
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(data, &def))

	assert.NoError(t, newFlagValues(cmd, def.Flags).validateFlags(), "the API decides which agent types are allowed")
}

func TestGraphQLErrorClass(t *testing.T) {
	assert.Equal(t, "", GraphQLErrorClass(errors.New("plain error")))
	assert.Equal(t, "", GraphQLErrorClass(nil))
}

func TestPrintErrorAndFail_ReturnsError(t *testing.T) {
	err := errors.New("boom")
	assert.Equal(t, err, PrintErrorAndFail(err))
}
