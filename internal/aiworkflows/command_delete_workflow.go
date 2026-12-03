package aiworkflows

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteAccountID      int
	deleteDeleteChannels bool
	deleteID             string
)

var CmdWorkflowsDeleteWorkflow = &cobra.Command{
	Use:   "delete-workflow",
	Short: "Delete workflows",
	Long:  `Delete workflows via the New Relic API.`,
	Example: `# Delete workflows
newrelic aiworkflows delete

# Delete with --accountId
newrelic aiworkflows delete --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Workflows.AiWorkflowsDeleteWorkflowWithContext(utils.SignalCtx, deleteAccountID, deleteDeleteChannels, deleteID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdWorkflowsDeleteWorkflow)
	CmdWorkflowsDeleteWorkflow.Flags().IntVar(&deleteAccountID, "accountId", 0, "accountId")
	CmdWorkflowsDeleteWorkflow.Flags().BoolVar(&deleteDeleteChannels, "deleteChannels", false, "deleteChannels")
	CmdWorkflowsDeleteWorkflow.Flags().StringVar(&deleteID, "id", "", "id")
	utils.LogIfError(CmdWorkflowsDeleteWorkflow.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowsDeleteWorkflow.MarkFlagRequired("id"))
}
