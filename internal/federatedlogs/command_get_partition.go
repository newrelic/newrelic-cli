package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getPartitionAccountID int
	getPartitionID        string
)

var CmdFederatedlogsGetPartition = &cobra.Command{
	Use:     "get-partition",
	Short:   "Get a federated logs partition",
	Long:    "Get a federated logs partition by account ID and partition ID.",
	Example: "newrelic federatedlogs get-partition --accountId 12345 --id abc-123",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Federatedlogs.GetPartitionWithContext(utils.SignalCtx, getPartitionAccountID, getPartitionID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdFederatedlogsGetPartition)
	CmdFederatedlogsGetPartition.Flags().IntVar(&getPartitionAccountID, "accountId", 0, "accountId")
	CmdFederatedlogsGetPartition.Flags().StringVar(&getPartitionID, "id", "", "id")
	utils.LogIfError(CmdFederatedlogsGetPartition.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdFederatedlogsGetPartition.MarkFlagRequired("id"))
}
