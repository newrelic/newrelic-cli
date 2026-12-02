package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	updateDatasetId   string
	updateDescription string
	updateName        string
)

var CmdUpdate = &cobra.Command{
	Use:   "update",
	Short: "Update an existing AIM dataset",
	Long:  "Update an existing AIM dataset with the specified dataset ID and optional metadata.",
	Example: `newrelic aimdataset update --datasetId my-dataset-id --name new-name
newrelic aimdataset update --datasetId my-dataset-id --description "Updated description"`,
	PreRun: client.RequireClient,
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
	Command.AddCommand(CmdUpdate)
	CmdUpdate.Flags().StringVar(&updateDatasetId, "datasetId", "", "The identifier of the dataset to update (REQUIRED)")
	CmdUpdate.Flags().StringVar(&updateDescription, "description", "", "Updated description of the dataset (optional)")
	CmdUpdate.Flags().StringVar(&updateName, "name", "", "Updated name of the dataset (optional)")
	utils.LogIfError(CmdUpdate.MarkFlagRequired("datasetId"))
}
