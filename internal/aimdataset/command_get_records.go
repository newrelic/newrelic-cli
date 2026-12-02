package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID    int
	getAimDatasetId string
	getCursor       string
	getRecordIds    []int
	getVersionId    string
)

var CmdAIMonitoringGetRecords = &cobra.Command{
	Use:   "get-records",
	Short: "Get records from an AIM dataset",
	Long:  `Fetch a page of records from a specific AIM dataset version via the New Relic API.`,
	Example: `# Get records from a dataset version
newrelic aimdataset get-records --accountId 123 --aimDatasetId my-dataset-id --cursor "" --versionId my-version-id`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		var cursorPtr *string
		if cmd.Flags().Changed("cursor") {
			cursorPtr = &getCursor
		}
		result, err := client.NRClient.AIMonitoring.GetRecordsWithContext(utils.SignalCtx, getAccountID, getAimDatasetId, cursorPtr, getRecordIds, getVersionId)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAIMonitoringGetRecords)
	CmdAIMonitoringGetRecords.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	CmdAIMonitoringGetRecords.Flags().StringVar(&getAimDatasetId, "aimDatasetId", "", "aimDatasetId")
	CmdAIMonitoringGetRecords.Flags().StringVar(&getCursor, "cursor", "", "cursor")
	CmdAIMonitoringGetRecords.Flags().IntSliceVar(&getRecordIds, "recordIds", nil, "recordIds")
	CmdAIMonitoringGetRecords.Flags().StringVar(&getVersionId, "versionId", "", "versionId")
	utils.LogIfError(CmdAIMonitoringGetRecords.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdAIMonitoringGetRecords.MarkFlagRequired("aimDatasetId"))
	utils.LogIfError(CmdAIMonitoringGetRecords.MarkFlagRequired("cursor"))
	utils.LogIfError(CmdAIMonitoringGetRecords.MarkFlagRequired("versionId"))
}
