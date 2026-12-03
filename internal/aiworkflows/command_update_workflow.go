package aiworkflows

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workflows"
)

var (
	updateAccountID                     int
	updateDeleteUnusedChannels          bool
	updateDestinationConfigurationsJSON string
	updateDestinationsEnabled           bool
	updateEnrichmentsJSON               string
	updateEnrichmentsEnabled            bool
	updateIssuesFilterJSON              string
	updateMutingRulesHandling           string
	updateName                          string
	updateWorkflowEnabled               bool
)

var CmdWorkflowsUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update a New Relic AI workflow",
	Long:    "Update an existing New Relic AI workflow with the specified configuration.",
	Example: `newrelic aiworkflows update --accountId 12345 --name my-workflow --destinationsEnabled true --enrichmentsEnabled true --mutingRulesHandling DONT_NOTIFY_FULLY_MUTED_ISSUES --workflowEnabled true`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		mutingRulesHandling := workflows.AiWorkflowsMutingRulesHandling(updateMutingRulesHandling)
		destEnabled := updateDestinationsEnabled
		enrichEnabled := updateEnrichmentsEnabled
		wfEnabled := updateWorkflowEnabled
		name := updateName

		input := workflows.AiWorkflowsUpdateWorkflowInput{
			DestinationsEnabled: &destEnabled,
			EnrichmentsEnabled:  &enrichEnabled,
			MutingRulesHandling: mutingRulesHandling,
			Name:                &name,
			WorkflowEnabled:     &wfEnabled,
		}

		if updateDestinationConfigurationsJSON != "" {
			var destConfigs []workflows.AiWorkflowsDestinationConfigurationInput
			utils.LogIfFatal(json.Unmarshal([]byte(updateDestinationConfigurationsJSON), &destConfigs))
			input.DestinationConfigurations = &destConfigs
		}

		if updateEnrichmentsJSON != "" {
			var enrichments workflows.AiWorkflowsUpdateEnrichmentsInput
			utils.LogIfFatal(json.Unmarshal([]byte(updateEnrichmentsJSON), &enrichments))
			input.Enrichments = &enrichments
		}

		if updateIssuesFilterJSON != "" {
			var issuesFilter workflows.AiWorkflowsUpdatedFilterInput
			utils.LogIfFatal(json.Unmarshal([]byte(updateIssuesFilterJSON), &issuesFilter))
			input.IssuesFilter = &issuesFilter
		}

		result, err := client.NRClient.Workflows.AiWorkflowsUpdateWorkflowWithContext(utils.SignalCtx, updateAccountID, updateDeleteUnusedChannels, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdWorkflowsUpdate)

	CmdWorkflowsUpdate.Flags().IntVar(&updateAccountID, "accountId", 0, "The account ID of the workflow to update")
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("accountId"))

	CmdWorkflowsUpdate.Flags().BoolVar(&updateDeleteUnusedChannels, "deleteUnusedChannels", false, "Whether to delete unused channels when updating the workflow")

	CmdWorkflowsUpdate.Flags().StringVar(&updateDestinationConfigurationsJSON, "destinationConfigurations", "", "JSON array of destination configuration inputs")

	CmdWorkflowsUpdate.Flags().BoolVar(&updateDestinationsEnabled, "destinationsEnabled", true, "Whether destinations are enabled for this workflow")
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("destinationsEnabled"))

	CmdWorkflowsUpdate.Flags().StringVar(&updateEnrichmentsJSON, "enrichments", "", "JSON object of update enrichments input")

	CmdWorkflowsUpdate.Flags().BoolVar(&updateEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for this workflow")
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("enrichmentsEnabled"))

	CmdWorkflowsUpdate.Flags().StringVar(&updateIssuesFilterJSON, "issuesFilter", "", "JSON object of issues filter input")

	CmdWorkflowsUpdate.Flags().StringVar(&updateMutingRulesHandling, "mutingRulesHandling", "", "How muting rules are handled (e.g. DONT_NOTIFY_FULLY_MUTED_ISSUES)")
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("mutingRulesHandling"))

	CmdWorkflowsUpdate.Flags().StringVar(&updateName, "name", "", "The name of the workflow")
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("name"))

	CmdWorkflowsUpdate.Flags().BoolVar(&updateWorkflowEnabled, "workflowEnabled", true, "Whether the workflow is enabled")
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("workflowEnabled"))
}
