package aiworkflows

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workflows"
)

var (
	createAccountID           int
	createName                string
	createDestinationsEnabled bool
	createEnrichmentsEnabled  bool
	createMutingRulesHandling string
	createWorkflowEnabled     bool
)

var CmdWorkflowsCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a New Relic AI workflow",
	Long:    "Create a New Relic AI workflow for the specified account.",
	Example: `newrelic aiworkflows create --accountId 12345 --name my-workflow --destinationsEnabled true --enrichmentsEnabled false --mutingRulesHandling DONT_NOTIFY_FULLY_MUTED_ISSUES --workflowEnabled true`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := workflows.AiWorkflowsCreateWorkflowInput{
			Name:                createName,
			DestinationsEnabled: createDestinationsEnabled,
			EnrichmentsEnabled:  createEnrichmentsEnabled,
			MutingRulesHandling: workflows.AiWorkflowsMutingRulesHandling(createMutingRulesHandling),
			WorkflowEnabled:     createWorkflowEnabled,
		}
		result, err := client.NRClient.Workflows.AiWorkflowsCreateWorkflowWithContext(utils.SignalCtx, createAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdWorkflowsCreate)

	CmdWorkflowsCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID for the workflow")
	CmdWorkflowsCreate.Flags().StringVar(&createName, "name", "", "The name of the workflow")
	CmdWorkflowsCreate.Flags().BoolVar(&createDestinationsEnabled, "destinationsEnabled", false, "Whether destinations are enabled for the workflow")
	CmdWorkflowsCreate.Flags().BoolVar(&createEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for the workflow")
	CmdWorkflowsCreate.Flags().StringVar(&createMutingRulesHandling, "mutingRulesHandling", "", "The muting rules handling setting for the workflow")
	CmdWorkflowsCreate.Flags().BoolVar(&createWorkflowEnabled, "workflowEnabled", false, "Whether the workflow is enabled")

	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("destinationsEnabled"))
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("enrichmentsEnabled"))
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("mutingRulesHandling"))
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("workflowEnabled"))
}
