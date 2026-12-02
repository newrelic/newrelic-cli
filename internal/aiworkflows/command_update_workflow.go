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

var CmdWorkflowsUpdate = &cobra.Command{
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
	Command.AddCommand(CmdWorkflowsUpdate)

	CmdWorkflowsUpdate.Flags().IntVar(&updateAccountID, "accountId", 0, "The account ID for the workflow")
	CmdWorkflowsUpdate.Flags().BoolVar(&updateDeleteUnusedChannels, "deleteUnusedChannels", false, "Whether to delete unused channels")
	CmdWorkflowsUpdate.Flags().StringVar(&updateName, "name", "", "The name of the workflow")
	CmdWorkflowsUpdate.Flags().BoolVar(&updateDestinationsEnabled, "destinationsEnabled", false, "Whether destinations are enabled for the workflow")
	CmdWorkflowsUpdate.Flags().BoolVar(&updateEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for the workflow")
	CmdWorkflowsUpdate.Flags().StringVar(&updateMutingRulesHandling, "mutingRulesHandling", "", "The muting rules handling setting for the workflow")
	CmdWorkflowsUpdate.Flags().BoolVar(&updateWorkflowEnabled, "workflowEnabled", false, "Whether the workflow is enabled")

	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("name"))
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("destinationsEnabled"))
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("enrichmentsEnabled"))
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("mutingRulesHandling"))
	utils.LogIfError(CmdWorkflowsUpdate.MarkFlagRequired("workflowEnabled"))
}
