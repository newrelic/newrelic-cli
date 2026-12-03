package keytransaction

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/keytransaction"
)

var (
	createApdexTarget        float64
	createApplicationGUID    string
	createBrowserApdexTarget float64
	createMetricName         string
	createName               string
)

var CmdCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a New Relic key transaction",
	Long:    "Create a New Relic key transaction for a given application and metric.",
	Example: `newrelic keytransaction create --apdexTarget 0.5 --applicationGUID <guid> --browserApdexTarget 0.5 --metricName "Controller/myapp/index" --name "My Key Transaction"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.KeyTransaction.KeyTransactionCreateWithContext(
			utils.SignalCtx,
			createApdexTarget,
			keytransaction.EntityGUID(createApplicationGUID),
			createBrowserApdexTarget,
			createMetricName,
			createName,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreate)
	CmdCreate.Flags().Float64Var(&createApdexTarget, "apdexTarget", 0, "Apdex target for the key transaction")
	CmdCreate.Flags().StringVar(&createApplicationGUID, "applicationGUID", "", "GUID of the application for the key transaction")
	CmdCreate.Flags().Float64Var(&createBrowserApdexTarget, "browserApdexTarget", 0, "Browser Apdex target for the key transaction")
	CmdCreate.Flags().StringVar(&createMetricName, "metricName", "", "Metric name for the key transaction")
	CmdCreate.Flags().StringVar(&createName, "name", "", "Name of the key transaction")
	utils.LogIfError(CmdCreate.MarkFlagRequired("applicationGUID"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("metricName"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("name"))
}
