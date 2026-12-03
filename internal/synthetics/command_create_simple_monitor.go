package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	createSimpleMonitorName   string
	createSimpleMonitorPeriod string
	createSimpleMonitorStatus string
	createSimpleMonitorURI    string
)

var CmdCreateSimpleMonitor = &cobra.Command{
	Use:     "create-simple-monitor",
	Short:   "Create a New Relic Synthetics simple (ping) monitor",
	Long:    "Create a New Relic Synthetics simple (ping) monitor for the specified account.",
	Example: `newrelic synthetics create-simple-monitor --name my-monitor --period EVERY_5_MINUTES --status ENABLED --uri https://example.com`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateSimpleMonitorInput{
			Name:   createSimpleMonitorName,
			Period: synthetics.SyntheticsMonitorPeriod(createSimpleMonitorPeriod),
			Status: synthetics.SyntheticsMonitorStatus(createSimpleMonitorStatus),
			Uri:    createSimpleMonitorURI,
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateSimpleMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateSimpleMonitor)

	CmdCreateSimpleMonitor.Flags().StringVarP(&createSimpleMonitorName, "name", "n", "", "The name of the simple monitor")
	CmdCreateSimpleMonitor.Flags().StringVarP(&createSimpleMonitorPeriod, "period", "p", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdCreateSimpleMonitor.Flags().StringVarP(&createSimpleMonitorStatus, "status", "s", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateSimpleMonitor.Flags().StringVarP(&createSimpleMonitorURI, "uri", "u", "", "The URI the monitor runs against")

	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("uri"))
}
