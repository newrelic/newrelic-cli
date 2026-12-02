package aiworkflows

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workflows"
)

var (
	updateAccountID            int
	updateDeleteUnusedChannels bool
	updateName                 string
	updateDestinationsEnabled  bool
	updateEnrichmentsEnabled   bool
	updateMutingRulesHandling  string
	updateWorkflowEnabled      bool
)

var CmdWorkflowUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update a New Relic AI workflow",
	Long:    "Update an existing New Relic AI workflow for the specified account.",
	Example: `newrelic aiworkflows update --accountId 12345 --name my-workflow --destinationsEnabled true --enrichmentsEnabled false --mutingRulesHandling DONT_NOTIFY_FULLY_MUTED_ISSUES --workflowEnabled true`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := workflows.AiWorkflowsUpdateWorkflowInput{
			Name:                &updateName,
			DestinationsEnabled: &updateDestinationsEnabled,
			EnrichmentsEnabled:  &updateEnrichmentsEnabled,
			MutingRulesHandling: workflows.AiWorkflowsMutingRulesHandling(updateMutingRulesHandling),
			WorkflowEnabled:     &updateWorkflowEnabled,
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
	CmdWorkflowUpdate.Flags().StringVar(&updateName, "name", "", "The name of the workflow")
	CmdWorkflowUpdate.Flags().BoolVar(&updateDestinationsEnabled, "destinationsEnabled", true, "Whether destinations are enabled for the workflow")
	CmdWorkflowUpdate.Flags().BoolVar(&updateEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for the workflow")
	CmdWorkflowUpdate.Flags().StringVar(&updateMutingRulesHandling, "mutingRulesHandling", "", "How muting rules are handled (e.g. DONT_NOTIFY_FULLY_MUTED_ISSUES)")
	CmdWorkflowUpdate.Flags().BoolVar(&updateWorkflowEnabled, "workflowEnabled", true, "Whether the workflow is enabled")

	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("name"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("destinationsEnabled"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("enrichmentsEnabled"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("mutingRulesHandling"))
	utils.LogIfError(CmdWorkflowUpdate.MarkFlagRequired("workflowEnabled"))
}
