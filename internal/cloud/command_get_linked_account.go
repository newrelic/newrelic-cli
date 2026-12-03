package cloud

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID int
	getID        int
)

var CmdCloudGetLinkedAccount = &cobra.Command{
	Use:   "get-linked-account",
	Short: "Get cloud",
	Long:  `Get cloud via the New Relic API.`,
	Example: `# Get cloud
newrelic cloud get

# Get with --accountId
newrelic cloud get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Cloud.GetLinkedAccountWithContext(utils.SignalCtx, getAccountID, getID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCloudGetLinkedAccount)
	CmdCloudGetLinkedAccount.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	CmdCloudGetLinkedAccount.Flags().IntVar(&getID, "id", 0, "id")
	utils.LogIfError(CmdCloudGetLinkedAccount.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCloudGetLinkedAccount.MarkFlagRequired("id"))
}
