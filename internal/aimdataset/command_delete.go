package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	deleteDatasetId string
)

var CmdAIMonitoringDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete aimonitoring",
	Long:  `Delete aimonitoring via the New Relic API.`,
	Example: `# Delete aimonitoring
newrelic aimdataset delete

# Delete with --datasetId
newrelic aimdataset delete --datasetId value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetDeleteInput{
			DatasetId: deleteDatasetId,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetDeleteWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAIMonitoringDelete)
	CmdAIMonitoringDelete.Flags().StringVar(&deleteDatasetId, "datasetId", "", "the identifier of the dataset to delete")
	utils.LogIfError(CmdAIMonitoringDelete.MarkFlagRequired("datasetId"))
}
