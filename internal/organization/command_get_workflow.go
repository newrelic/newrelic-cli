package organization

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getName string
	getVersion int
)

var CmdOrganizationGetWorkflow = &cobra.Command{
	Use:   "get-workflow",
	Short: "Get organization",
	Long: `Get organization via the New Relic API.`,
	Example: `# Get organization
newrelic organization get

# Get with --name
newrelic organization get --name value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Organization.GetWorkflowWithContext(utils.SignalCtx, getName, getVersion)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdOrganizationGetWorkflow)
	CmdOrganizationGetWorkflow.Flags().StringVar(&getName, "name", "", "name")
	CmdOrganizationGetWorkflow.Flags().IntVar(&getVersion, "version", 0, "version")
	utils.LogIfError(CmdOrganizationGetWorkflow.MarkFlagRequired("name"))
	utils.LogIfError(CmdOrganizationGetWorkflow.MarkFlagRequired("version"))
}
