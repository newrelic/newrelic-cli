package aimonitoring

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	datasetUpdateID          string
	datasetUpdateName        string
	datasetUpdateDescription string
)

var cmdDatasetUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update an AI Monitoring dataset's metadata",
	Long:    "Update an AI Monitoring dataset's metadata, including its name and description.",
	Example: `newrelic aimonitoring dataset update --id <datasetId> --name "New Name" --description "Updated description"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetUpdateInput{
			DatasetId:   datasetUpdateID,
			Name:        datasetUpdateName,
			Description: datasetUpdateDescription,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetUpdateWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	cmdDataset.AddCommand(cmdDatasetUpdate)
	cmdDatasetUpdate.Flags().StringVar(&datasetUpdateID, "id", "", "the ID of the dataset to update")
	cmdDatasetUpdate.Flags().StringVar(&datasetUpdateName, "name", "", "the new display name for the dataset")
	cmdDatasetUpdate.Flags().StringVar(&datasetUpdateDescription, "description", "", "the new description for the dataset")
	utils.LogIfError(cmdDatasetUpdate.MarkFlagRequired("id"))
}
