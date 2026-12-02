package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getSetupAccountID int
	getSetupID        string
)

var CmdFederatedlogsGetSetup = &cobra.Command{
	Use:   "get-setup",
	Short: "Get a federated logs setup",
	Long:  `Get a federated logs setup via the New Relic API.`,
	Example: `# Get a federated logs setup
newrelic federatedlogs get-setup --accountId 123 --id abc123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Federatedlogs.GetSetupWithContext(utils.SignalCtx, getSetupAccountID, getSetupID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFederatedlogsGetSetup)
	CmdFederatedlogsGetSetup.Flags().IntVar(&getSetupAccountID, "accountId", 0, "accountId")
	CmdFederatedlogsGetSetup.Flags().StringVar(&getSetupID, "id", "", "id")
	utils.LogIfError(CmdFederatedlogsGetSetup.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdFederatedlogsGetSetup.MarkFlagRequired("id"))
}
