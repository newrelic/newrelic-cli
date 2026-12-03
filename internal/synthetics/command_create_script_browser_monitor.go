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
	createScriptBrowserMonitorName             string
	createScriptBrowserMonitorPeriod           string
	createScriptBrowserMonitorStatus           string
	createScriptBrowserMonitorScript           string
	createScriptBrowserMonitorPublicLocations  []string
	createScriptBrowserMonitorPrivateLocations []string
)

var CmdCreateScriptBrowserMonitor = &cobra.Command{
	Use:     "create-script-browser-monitor",
	Short:   "Create a New Relic Synthetics Script Browser monitor",
	Long:    "Create a New Relic Synthetics Script Browser monitor using the NerdGraph API.",
	Example: `newrelic synthetics create-script-browser-monitor --name my-monitor --period EVERY_5_MINUTES --status ENABLED --script "console.log('hello')" --publicLocations AWS_US_EAST_1`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateScriptBrowserMonitorInput{
			Name:   createScriptBrowserMonitorName,
			Period: synthetics.SyntheticsMonitorPeriod(createScriptBrowserMonitorPeriod),
			Status: synthetics.SyntheticsMonitorStatus(createScriptBrowserMonitorStatus),
			Script: createScriptBrowserMonitorScript,
			Locations: synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public: createScriptBrowserMonitorPublicLocations,
			},
		}

		if len(createScriptBrowserMonitorPrivateLocations) > 0 {
			for _, pl := range createScriptBrowserMonitorPrivateLocations {
				input.Locations.Private = append(input.Locations.Private, synthetics.SyntheticsPrivateLocationInput{
					GUID: pl,
				})
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateScriptBrowserMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateScriptBrowserMonitor)

	CmdCreateScriptBrowserMonitor.Flags().StringVarP(&createScriptBrowserMonitorName, "name", "n", "", "The name of the Script Browser monitor")
	CmdCreateScriptBrowserMonitor.Flags().StringVarP(&createScriptBrowserMonitorPeriod, "period", "p", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdCreateScriptBrowserMonitor.Flags().StringVarP(&createScriptBrowserMonitorStatus, "status", "s", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateScriptBrowserMonitor.Flags().StringVarP(&createScriptBrowserMonitorScript, "script", "", "", "The script content for the Script Browser monitor")
	CmdCreateScriptBrowserMonitor.Flags().StringSliceVarP(&createScriptBrowserMonitorPublicLocations, "publicLocations", "", []string{}, "Public locations from which the monitor runs")
	CmdCreateScriptBrowserMonitor.Flags().StringSliceVarP(&createScriptBrowserMonitorPrivateLocations, "privateLocations", "", []string{}, "Private location GUIDs from which the monitor runs")

	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("script"))
}
