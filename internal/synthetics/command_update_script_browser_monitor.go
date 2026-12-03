package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateScriptBrowserMonitorGUID             string
	updateScriptBrowserMonitorName             string
	updateScriptBrowserMonitorPeriod           string
	updateScriptBrowserMonitorStatus           string
	updateScriptBrowserMonitorScript           string
	updateScriptBrowserMonitorPublicLocations  []string
	updateScriptBrowserMonitorPrivateLocations []string
)

var CmdUpdateScriptBrowserMonitor = &cobra.Command{
	Use:     "update-script-browser-monitor",
	Short:   "Update a New Relic Synthetics Script Browser monitor",
	Long:    "Update a New Relic Synthetics Script Browser monitor by GUID.",
	Example: `newrelic synthetics update-script-browser-monitor --guid <monitorGUID> --name my-monitor --status ENABLED --period EVERY_5_MINUTES --script "console.log('hello')" --publicLocations "AWS_US_EAST_1"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateScriptBrowserMonitorInput{
			Name:   updateScriptBrowserMonitorName,
			Period: synthetics.SyntheticsMonitorPeriod(updateScriptBrowserMonitorPeriod),
			Status: synthetics.SyntheticsMonitorStatus(updateScriptBrowserMonitorStatus),
			Script: updateScriptBrowserMonitorScript,
			Locations: synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public: updateScriptBrowserMonitorPublicLocations,
			},
		}

		if len(updateScriptBrowserMonitorPrivateLocations) > 0 {
			for _, pl := range updateScriptBrowserMonitorPrivateLocations {
				input.Locations.Private = append(input.Locations.Private, synthetics.SyntheticsPrivateLocationInput{
					GUID: pl,
				})
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsUpdateScriptBrowserMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(updateScriptBrowserMonitorGUID),
			input,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateScriptBrowserMonitor)

	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserMonitorGUID, "guid", "", "The GUID of the Script Browser monitor to update")
	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserMonitorName, "name", "", "The name of the monitor")
	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserMonitorPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserMonitorStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserMonitorScript, "script", "", "The script that the monitor runs")
	CmdUpdateScriptBrowserMonitor.Flags().StringSliceVar(&updateScriptBrowserMonitorPublicLocations, "publicLocations", []string{}, "Public locations from which the monitor runs")
	CmdUpdateScriptBrowserMonitor.Flags().StringSliceVar(&updateScriptBrowserMonitorPrivateLocations, "privateLocations", []string{}, "Private location GUIDs from which the monitor runs")

	utils.LogIfError(CmdUpdateScriptBrowserMonitor.MarkFlagRequired("guid"))
}
