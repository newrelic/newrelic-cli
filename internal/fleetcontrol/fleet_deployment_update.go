package fleetcontrol

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-client-go/v2/pkg/fleetcontrol"
)

// handleFleetUpdateDeployment implements the 'update-deployment' command to update an existing fleet deployment.
//
// This command updates a deployment's metadata and configuration, including:
//   - Name and description
//   - Agent configurations (type, version, and configuration versions)
//   - Tags
//
// Agent configuration is set with --agent "AgentType:Version:ConfigVersionID1,ConfigVersionID2"
// (repeat the flag for multiple agents). The legacy --configuration-version-ids flag is no longer
// supported on update and is rejected before any API call.
//
// The command:
// 1. Rejects the legacy --configuration-version-ids flag
// 2. Parses agent specifications from the --agent flag
// 3. Builds update input with only provided fields
// 4. Parses tags if provided
// 5. Calls the New Relic API to update the deployment
//
// Parameters:
//   - cmd: The cobra command being executed
//   - args: Command arguments (not used)
//   - flags: Validated flag values from YAML configuration
//
// Returns:
//   - Error if deployment update fails, nil on success
func handleFleetUpdateDeployment(cmd *cobra.Command, args []string, flags *FlagValues) error {
	// Get typed flag values - no hardcoded strings!
	f := flags.UpdateDeployment()

	if err := validateUpdateDeploymentFlags(f); err != nil {
		return PrintError(err)
	}

	// Build the update input for the API
	updateInput := fleetcontrol.FleetControlFleetDeploymentUpdateInput{}

	// Add name if provided
	if f.Name != "" {
		updateInput.Name = f.Name
	}

	// Add description if provided
	if f.Description != "" {
		updateInput.Description = f.Description
	}

	// Parse --agent: "AgentType:Version:ConfigVersionID1,ConfigVersionID2"
	if len(f.Agent) > 0 {
		var agents []fleetcontrol.FleetControlAgentInput
		for _, agentSpec := range f.Agent {
			agent, err := ParseAgentSpec(agentSpec)
			if err != nil {
				return PrintError(fmt.Errorf("invalid --agent format '%s': %w", agentSpec, err))
			}
			agents = append(agents, agent)
		}
		updateInput.Agents = agents
	}

	// Parse tags if provided
	if len(f.Tags) > 0 {
		tags, err := ParseTags(f.Tags)
		if err != nil {
			return PrintError(fmt.Errorf("invalid tags format: %w", err))
		}
		updateInput.Tags = tags
	}

	// Call New Relic API to update the deployment
	result, err := client.NRClient.FleetControl.FleetControlUpdateFleetDeployment(
		updateInput,
		f.DeploymentID,
	)
	if err != nil {
		return PrintError(fmt.Errorf("failed to update fleet deployment: %w", err))
	}

	// Print the updated deployment entity to stdout with status wrapper
	return PrintDeploymentSuccess(result.Entity)
}

// validateUpdateDeploymentFlags rejects the legacy --configuration-version-ids flag. The flag sent
// a top-level configurationVersionList, which the API deprecated in favor of agents[], and it
// carried no agent type or version, so it cannot be converted to the --agent form.
func validateUpdateDeploymentFlags(f UpdateDeploymentFlags) error {
	if len(f.ConfigurationVersionIDs) > 0 {
		return fmt.Errorf("--configuration-version-ids is no longer supported on 'deployment update'. " +
			"Use --agent \"AgentType:Version:ConfigVersionID1,ConfigVersionID2\" instead (repeat the flag for multiple agents)")
	}
	return nil
}
