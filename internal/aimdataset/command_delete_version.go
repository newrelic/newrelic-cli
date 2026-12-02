package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	deleteVersionId string
)

var CmdAIMonitoringDeleteVersion = &cobra.Command{
	Use:   "delete-version",
	Short: "Delete aimonitoring",
	Long:  `Delete aimonitoring via the New Relic API.`,
	Example: `# Delete aimonitoring
newrelic aimdataset delete

# Delete with --datasetId
newrelic aimdataset delete --datasetId value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetDeleteVersionInput{
			DatasetId: deleteDatasetId,
			VersionId: deleteVersionId,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetDeleteVersionWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAIMonitoringDeleteVersion)
	CmdAIMonitoringDeleteVersion.Flags().StringVar(&deleteDatasetId, "datasetId", "", "the identifier of the dataset the version belongs to")
	CmdAIMonitoringDeleteVersion.Flags().StringVar(&deleteVersionId, "versionId", "", "the identifier of the dataset version to delete")
	utils.LogIfError(CmdAIMonitoringDeleteVersion.MarkFlagRequired("datasetId"))
	utils.LogIfError(CmdAIMonitoringDeleteVersion.MarkFlagRequired("versionId"))
}
