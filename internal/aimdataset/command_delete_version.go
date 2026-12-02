package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	deleteVersionDatasetId string
	deleteVersionId        string
)

var CmdAIMonitoringDeleteVersion = &cobra.Command{
	Use:   "delete-version",
	Short: "Delete a version of an AIM dataset",
	Long:  `Delete a specific version of an AIM dataset via the New Relic API.`,
	Example: `# Delete a dataset version
newrelic aimdataset delete-version --datasetId my-dataset-id --versionId my-version-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetDeleteVersionInput{
			DatasetId: deleteVersionDatasetId,
			VersionId: deleteVersionId,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetDeleteVersionWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAIMonitoringDeleteVersion)
	CmdAIMonitoringDeleteVersion.Flags().StringVar(&deleteVersionDatasetId, "datasetId", "", "the identifier of the dataset the version belongs to")
	CmdAIMonitoringDeleteVersion.Flags().StringVar(&deleteVersionId, "versionId", "", "the identifier of the dataset version to delete")
	utils.LogIfError(CmdAIMonitoringDeleteVersion.MarkFlagRequired("datasetId"))
	utils.LogIfError(CmdAIMonitoringDeleteVersion.MarkFlagRequired("versionId"))
}
