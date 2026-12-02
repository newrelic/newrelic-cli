package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	upsertRecordsDatasetId       string
	upsertRecordsDeleteRecordIds []int
	upsertRecordsMessage         string
)

var CmdDatasetUpsertRecords = &cobra.Command{
	Use:     "upsert-records",
	Short:   "Upsert records in an AIM dataset",
	Long:    "Upsert records into an existing AIM dataset, optionally deleting records by ID and providing a message.",
	Example: "newrelic aimdataset upsert-records --datasetId my-dataset-id --deleteRecordIds 1,2,3",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetUpsertRecordsInput{
			DatasetId:       upsertRecordsDatasetId,
			DeleteRecordIds: upsertRecordsDeleteRecordIds,
			Message:         upsertRecordsMessage,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetUpsertRecordsWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDatasetUpsertRecords)

	CmdDatasetUpsertRecords.Flags().StringVar(&upsertRecordsDatasetId, "datasetId", "", "The identifier of the dataset to upsert records into (REQUIRED)")
	CmdDatasetUpsertRecords.Flags().IntSliceVar(&upsertRecordsDeleteRecordIds, "deleteRecordIds", []int{}, "List of record IDs to delete (REQUIRED)")
	CmdDatasetUpsertRecords.Flags().StringVar(&upsertRecordsMessage, "message", "", "Message for the upsert operation (optional)")

	utils.LogIfError(CmdDatasetUpsertRecords.MarkFlagRequired("datasetId"))
	utils.LogIfError(CmdDatasetUpsertRecords.MarkFlagRequired("deleteRecordIds"))
}
