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

var CmdWorkflowCreate = &cobra.Command{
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
	Command.AddCommand(CmdWorkflowCreate)

	CmdWorkflowCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID to create the workflow in")
	CmdWorkflowCreate.Flags().StringVar(&createName, "name", "", "The name of the workflow")
	CmdWorkflowCreate.Flags().BoolVar(&createDestinationsEnabled, "destinationsEnabled", true, "Whether destinations are enabled for the workflow")
	CmdWorkflowCreate.Flags().BoolVar(&createEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for the workflow")
	CmdWorkflowCreate.Flags().StringVar(&createMutingRulesHandling, "mutingRulesHandling", "", "How muting rules are handled (e.g. DONT_NOTIFY_FULLY_MUTED_ISSUES)")
	CmdWorkflowCreate.Flags().BoolVar(&createWorkflowEnabled, "workflowEnabled", true, "Whether the workflow is enabled")

	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("destinationsEnabled"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("enrichmentsEnabled"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("mutingRulesHandling"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("workflowEnabled"))
}
