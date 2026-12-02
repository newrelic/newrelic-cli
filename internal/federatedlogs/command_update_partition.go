package federatedlogs

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/federatedlogs"
)

var (
	updatePartitionAccountID int
	updatePartitionID        string
	updatePartitionName      string
)

var CmdUpdatePartition = &cobra.Command{
	Use:     "update-partition",
	Short:   "Update a federated logs partition",
	Long:    "Update an existing federated logs partition for the specified account.",
	Example: "newrelic federatedlogs update-partition --accountId 12345 --id abc-123 --name my-partition",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := federatedlogs.FederatedLogsUpdatePartitionInput{
			Name: updatePartitionName,
		}
		result, err := client.NRClient.Federatedlogs.FederatedLogsUpdatePartitionWithContext(utils.SignalCtx, updatePartitionAccountID, updatePartitionID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdatePartition)
	CmdUpdatePartition.Flags().IntVar(&updatePartitionAccountID, "accountId", 0, "The account ID for the partition")
	CmdUpdatePartition.Flags().StringVar(&updatePartitionID, "id", "", "The ID of the partition to update")
	CmdUpdatePartition.Flags().StringVar(&updatePartitionName, "name", "", "The name of the partition")
	utils.LogIfError(CmdUpdatePartition.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdUpdatePartition.MarkFlagRequired("id"))
	utils.LogIfError(CmdUpdatePartition.MarkFlagRequired("name"))
}
