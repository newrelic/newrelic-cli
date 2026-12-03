package workflowautomation

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID int
	getName      string
	getVersion   int
)

var CmdWorkflowAutomationGetWorkflow = &cobra.Command{
	Use:   "get-workflow",
	Short: "Get workflowautomation",
	Long:  `Get workflowautomation via the New Relic API.`,
	Example: `# Get workflowautomation
newrelic workflowautomation get

# Get with --accountId
newrelic workflowautomation get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.WorkflowAutomation.GetWorkflowWithContext(utils.SignalCtx, getAccountID, getName, getVersion)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdWorkflowAutomationGetWorkflow)
	CmdWorkflowAutomationGetWorkflow.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	CmdWorkflowAutomationGetWorkflow.Flags().StringVar(&getName, "name", "", "name")
	CmdWorkflowAutomationGetWorkflow.Flags().IntVar(&getVersion, "version", 0, "version")
	utils.LogIfError(CmdWorkflowAutomationGetWorkflow.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowAutomationGetWorkflow.MarkFlagRequired("name"))
	utils.LogIfError(CmdWorkflowAutomationGetWorkflow.MarkFlagRequired("version"))
}
