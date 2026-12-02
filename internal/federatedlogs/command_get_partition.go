package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID int
	getID        string
)

var CmdFederatedlogsGetPartition = &cobra.Command{
	Use:   "get-partition",
	Short: "Get federatedlogs",
	Long:  `Get federatedlogs via the New Relic API.`,
	Example: `# Get federatedlogs
newrelic federatedlogs get

# Get with --accountId
newrelic federatedlogs get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Federatedlogs.GetPartitionWithContext(utils.SignalCtx, getAccountID, getID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFederatedlogsGetPartition)
	CmdFederatedlogsGetPartition.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	CmdFederatedlogsGetPartition.Flags().StringVar(&getID, "id", "", "id")
	utils.LogIfError(CmdFederatedlogsGetPartition.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdFederatedlogsGetPartition.MarkFlagRequired("id"))
}
