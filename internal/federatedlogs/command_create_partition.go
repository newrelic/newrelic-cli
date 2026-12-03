package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	createPartitionAccountID int
	createPartitionSetupID   string
	createPartitionName      string
)

var CmdCreatePartition = &cobra.Command{
	Use:     "create-partition",
	Short:   "Create a federated logs partition",
	Long:    "Create a new federated logs partition for the specified account and setup.",
	Example: "newrelic federatedlogs create-partition --accountId 12345 --setupId abc-123 --name my-partition",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.FederatedLogsCreatePartitionInput{
			Name: createPartitionName,
		}
		result, err := client.NRClient.Federatedlogs.FederatedLogsCreatePartitionWithContext(utils.SignalCtx, createPartitionAccountID, input, createPartitionSetupID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreatePartition)
	CmdCreatePartition.Flags().IntVar(&createPartitionAccountID, "accountId", 0, "The account ID for the partition")
	CmdCreatePartition.Flags().StringVar(&createPartitionSetupID, "setupId", "", "The setup ID to associate the partition with")
	CmdCreatePartition.Flags().StringVar(&createPartitionName, "name", "", "The name of the partition")
	utils.LogIfError(CmdCreatePartition.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreatePartition.MarkFlagRequired("setupId"))
	utils.LogIfError(CmdCreatePartition.MarkFlagRequired("name"))
}
