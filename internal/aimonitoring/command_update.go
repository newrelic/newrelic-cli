package aimonitoring

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	updateDatasetId    string
	updateDescription  string
	updateName         string
)

var CmdDatasetUpdate = &cobra.Command{
	Use:     "dataset-update",
	Short:   "Update an AI Monitoring dataset's metadata",
	Long:    "Update the metadata (name, description, tags) of an existing AI Monitoring dataset.",
	Example: "newrelic aimonitoring dataset-update --datasetId abc123 --name \"My Dataset\" --description \"Updated description\"",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetUpdateInput{
			DatasetId:   updateDatasetId,
			Description: updateDescription,
			Name:        updateName,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetUpdateWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDatasetUpdate)

	CmdDatasetUpdate.Flags().StringVar(&updateDatasetId, "datasetId", "", "The identifier of the dataset to update")
	CmdDatasetUpdate.Flags().StringVar(&updateDescription, "description", "", "The new description for the dataset")
	CmdDatasetUpdate.Flags().StringVar(&updateName, "name", "", "The new display name for the dataset")

	utils.LogIfError(CmdDatasetUpdate.MarkFlagRequired("datasetId"))
}
