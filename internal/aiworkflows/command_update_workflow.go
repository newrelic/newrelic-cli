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

var CmdWorkflowUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update a New Relic AI workflow",
	Long:    "Update an existing New Relic AI workflow with the specified configuration.",
	Example: `newrelic aiworkflows update --accountId 12345 --name my-workflow --destinationsEnabled true --enrichmentsEnabled true --mutingRulesHandling DONT_NOTIFY_FULLY_MUTED_ISSUES --workflowEnabled true`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := workflows.AiWorkflowsUpdateWorkflowInput{
			MutingRulesHandling: workflows.AiWorkflowsMutingRulesHandling(updateMutingRulesHandling),
		}

		if updateDestinationsEnabled {
			input.DestinationsEnabled = &updateDestinationsEnabled
		}

		if updateEnrichmentsEnabled {
			input.EnrichmentsEnabled = &updateEnrichmentsEnabled
		}

		if updateName != "" {
			input.Name = &updateName
		}

		if updateWorkflowEnabled {
			input.WorkflowEnabled = &updateWorkflowEnabled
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
	Command.AddCommand(CmdWorkflowUpdate)

	CmdWorkflowUpdate.Flags().IntVar(&updateAccountID, "accountId", 0, "The account ID of the workflow to update")
	CmdWorkflowUpdate.Flags().BoolVar(&updateDeleteUnusedChannels, "deleteUnusedChannels", false, "Whether to delete unused channels when updating the workflow")
	CmdWorkflowUpdate.Flags().StringVar(&updateDestinationConfigurationsJSON, "destinationConfigurations", "", "JSON array of destination configuration inputs")
	CmdWorkflowUpdate.Flags().BoolVar(&updateDestinationsEnabled, "destinationsEnabled", false, "Whether destinations are enabled for this workflow")
	CmdWorkflowUpdate.Flags().StringVar(&updateEnrichmentsJSON, "enrichments", "", "JSON object of enrichments input")
	CmdWorkflowUpdate.Flags().BoolVar(&updateEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for this workflow")
	CmdWorkflowUpdate.Flags().StringVar(&updateIssuesFilterJSON, "issuesFilter", "", "JSON object of issues filter input")
	CmdWorkflowUpdate.Flags().StringVar(&updateMutingRulesHandling, "mutingRulesHandling", "", "How muting rules are handled for this workflow")
	CmdWorkflowUpdate.Flags().StringVar(&updateName, "name", "", "The name of the workflow")
	CmdWorkflowUpdate.Flags().BoolVar(&updateWorkflowEnabled, "workflowEnabled", false, "Whether the workflow is enabled")

	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("destinationsEnabled"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("enrichmentsEnabled"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("mutingRulesHandling"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("name"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("workflowEnabled"))
}
