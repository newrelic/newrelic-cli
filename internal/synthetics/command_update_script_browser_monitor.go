package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateScriptBrowserMonitorGUID       string
	updateScriptBrowserMonitorName       string
	updateScriptBrowserMonitorPeriod     string
	updateScriptBrowserMonitorStatus     string
	updateScriptBrowserMonitorScript     string
	updateScriptBrowserMonitorPublic     []string
	updateScriptBrowserMonitorPrivateIDs []string
	updateScriptBrowserMonitorBrowsers   []string
	updateScriptBrowserMonitorDevices    []string
	updateScriptBrowserMonitorApdex      float64
	updateScriptBrowserRuntimeType       string
	updateScriptBrowserRuntimeVersion    string
	updateScriptBrowserScriptLanguage    string
)

var CmdUpdateScriptBrowserMonitor = &cobra.Command{
	Use:   "update-script-browser-monitor",
	Short: "Update a New Relic Synthetics Script Browser monitor",
	Long:  "Update a New Relic Synthetics Script Browser monitor with the specified configuration.",
	Example: `newrelic synthetics update-script-browser-monitor --guid <monitorGUID> --name my-monitor --period EVERY_5_MINUTES --status ENABLED --script "console.log('hello')"
newrelic synthetics update-script-browser-monitor --guid <monitorGUID> --name my-monitor --public "AWS_US_EAST_1" --browsers CHROME`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateScriptBrowserMonitorInput{
			Name:        updateScriptBrowserMonitorName,
			Period:      synthetics.SyntheticsMonitorPeriod(updateScriptBrowserMonitorPeriod),
			Status:      synthetics.SyntheticsMonitorStatus(updateScriptBrowserMonitorStatus),
			Script:      updateScriptBrowserMonitorScript,
			ApdexTarget: updateScriptBrowserMonitorApdex,
		}

		if len(updateScriptBrowserMonitorPublic) > 0 || len(updateScriptBrowserMonitorPrivateIDs) > 0 {
			var privateLocations []synthetics.SyntheticsPrivateLocationInput
			for _, id := range updateScriptBrowserMonitorPrivateIDs {
				privateLocations = append(privateLocations, synthetics.SyntheticsPrivateLocationInput{
					GUID: id,
				})
			}
			input.Locations = synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public:  updateScriptBrowserMonitorPublic,
				Private: privateLocations,
			}
		}

		for _, b := range updateScriptBrowserMonitorBrowsers {
			input.Browsers = append(input.Browsers, synthetics.SyntheticsBrowser(b))
		}

		for _, d := range updateScriptBrowserMonitorDevices {
			input.Devices = append(input.Devices, synthetics.SyntheticsDevice(d))
		}

		if updateScriptBrowserRuntimeType != "" || updateScriptBrowserRuntimeVersion != "" || updateScriptBrowserScriptLanguage != "" {
			input.Runtime = &synthetics.SyntheticsRuntimeInput{
				RuntimeType:        updateScriptBrowserRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(updateScriptBrowserRuntimeVersion),
				ScriptLanguage:     updateScriptBrowserScriptLanguage,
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
	CmdUpdateScriptBrowserMonitor.Flags().Float64Var(&updateScriptBrowserMonitorApdex, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdUpdateScriptBrowserMonitor.Flags().StringSliceVar(&updateScriptBrowserMonitorPublic, "public", []string{}, "Public locations from which the monitor runs")
	CmdUpdateScriptBrowserMonitor.Flags().StringSliceVar(&updateScriptBrowserMonitorPrivateIDs, "private", []string{}, "Private location GUIDs from which the monitor runs")
	CmdUpdateScriptBrowserMonitor.Flags().StringSliceVar(&updateScriptBrowserMonitorBrowsers, "browsers", []string{}, "Browsers the monitor uses (e.g. CHROME, FIREFOX)")
	CmdUpdateScriptBrowserMonitor.Flags().StringSliceVar(&updateScriptBrowserMonitorDevices, "devices", []string{}, "Devices the monitor uses (e.g. DESKTOP, MOBILE_PORTRAIT)")
	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserRuntimeType, "runtimeType", "", "The runtime type for the monitor")
	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserRuntimeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor")
	CmdUpdateScriptBrowserMonitor.Flags().StringVar(&updateScriptBrowserScriptLanguage, "scriptLanguage", "", "The script language for the monitor")

	utils.LogIfError(CmdUpdateScriptBrowserMonitor.MarkFlagRequired("guid"))
}
