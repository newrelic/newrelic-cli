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
	simpleBrowserName    string
	simpleBrowserPeriod  string
	simpleBrowserStatus  string
	simpleBrowserUri     string
	simpleBrowserPublic  []string
	simpleBrowserPrivate []string
)

var CmdCreateSimpleBrowserMonitor = &cobra.Command{
	Use:     "create-simple-browser-monitor",
	Short:   "Create a New Relic Synthetics simple browser monitor",
	Long:    "Create a New Relic Synthetics simple browser monitor for the given account.",
	Example: `newrelic synthetics create-simple-browser-monitor --name my-monitor --period EVERY_5_MINUTES --status ENABLED --uri https://example.com --public "AWS_US_EAST_1"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateSimpleBrowserMonitorInput{
			Name:   simpleBrowserName,
			Period: synthetics.SyntheticsMonitorPeriod(simpleBrowserPeriod),
			Status: synthetics.SyntheticsMonitorStatus(simpleBrowserStatus),
			Uri:    simpleBrowserUri,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  simpleBrowserPublic,
				Private: simpleBrowserPrivate,
			},
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateSimpleBrowserMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateSimpleBrowserMonitor)

	CmdCreateSimpleBrowserMonitor.Flags().StringVarP(&simpleBrowserName, "name", "n", "", "The name of the simple browser monitor")
	CmdCreateSimpleBrowserMonitor.Flags().StringVarP(&simpleBrowserPeriod, "period", "p", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdCreateSimpleBrowserMonitor.Flags().StringVarP(&simpleBrowserStatus, "status", "s", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateSimpleBrowserMonitor.Flags().StringVarP(&simpleBrowserUri, "uri", "u", "", "The URI the monitor runs against")
	CmdCreateSimpleBrowserMonitor.Flags().StringSliceVar(&simpleBrowserPublic, "public", []string{}, "Public locations from which the monitor runs")
	CmdCreateSimpleBrowserMonitor.Flags().StringSliceVar(&simpleBrowserPrivate, "private", []string{}, "Private locations from which the monitor runs")

	utils.LogIfError(CmdCreateSimpleBrowserMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateSimpleBrowserMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateSimpleBrowserMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateSimpleBrowserMonitor.MarkFlagRequired("uri"))
}
