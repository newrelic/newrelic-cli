package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	createFromCsvCsv         string
	createFromCsvDescription string
	createFromCsvMessage     string
	createFromCsvName        string
)

var CmdCreateFromCsv = &cobra.Command{
	Use:   "create-from-csv",
	Short: "Create a new AIM dataset from a CSV",
	Long:  "Create a new AIM dataset by importing records from a CSV string with the specified name and optional metadata.",
	Example: `newrelic aimdataset create-from-csv --name my-dataset --csv "col1,col2\nval1,val2"
newrelic aimdataset create-from-csv --name my-dataset --csv "col1,col2\nval1,val2" --description "My CSV dataset"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetCreateFromCsvInput{
			Csv:         createFromCsvCsv,
			Description: createFromCsvDescription,
			Message:     createFromCsvMessage,
			Name:        createFromCsvName,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetCreateFromCsvWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateFromCsv)
	CmdCreateFromCsv.Flags().StringVar(&createFromCsvCsv, "csv", "", "CSV content to import into the dataset (REQUIRED)")
	CmdCreateFromCsv.Flags().StringVar(&createFromCsvDescription, "description", "", "Description of the dataset (optional)")
	CmdCreateFromCsv.Flags().StringVar(&createFromCsvMessage, "message", "", "Message for the dataset (optional)")
	CmdCreateFromCsv.Flags().StringVar(&createFromCsvName, "name", "", "Name of the dataset (REQUIRED)")
	utils.LogIfError(CmdCreateFromCsv.MarkFlagRequired("csv"))
	utils.LogIfError(CmdCreateFromCsv.MarkFlagRequired("name"))
}
