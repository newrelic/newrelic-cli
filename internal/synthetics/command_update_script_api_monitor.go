package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateScriptAPIMonitorGUID            string
	updateScriptAPIMonitorName            string
	updateScriptAPIMonitorPeriod          string
	updateScriptAPIMonitorStatus          string
	updateScriptAPIMonitorScript          string
	updateScriptAPIMonitorApdexTarget     float64
	updateScriptAPIMonitorPublicLocations []string
	updateScriptAPIMonitorRuntimeType     string
	updateScriptAPIMonitorRuntimeVersion  string
	updateScriptAPIMonitorScriptLanguage  string
)

var CmdUpdateScriptAPIMonitor = &cobra.Command{
	Use:   "update-script-api-monitor",
	Short: "Update a New Relic Synthetics Script API monitor",
	Long:  "Update a New Relic Synthetics Script API monitor with the specified configuration.",
	Example: `newrelic synthetics update-script-api-monitor --guid <monitorGUID> --name my-monitor --period EVERY_5_MINUTES --status ENABLED --script "console.log('hello')"
newrelic synthetics update-script-api-monitor --guid <monitorGUID> --name my-monitor --period EVERY_HOUR --status ENABLED --script "console.log('hello')" --publicLocations "US_EAST_1,US_WEST_1"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateScriptAPIMonitorInput{}

		if updateScriptAPIMonitorName != "" {
			input.Name = updateScriptAPIMonitorName
		}
		if updateScriptAPIMonitorPeriod != "" {
			input.Period = synthetics.SyntheticsMonitorPeriod(updateScriptAPIMonitorPeriod)
		}
		if updateScriptAPIMonitorStatus != "" {
			input.Status = synthetics.SyntheticsMonitorStatus(updateScriptAPIMonitorStatus)
		}
		if updateScriptAPIMonitorScript != "" {
			input.Script = updateScriptAPIMonitorScript
		}
		if updateScriptAPIMonitorApdexTarget != 0 {
			input.ApdexTarget = updateScriptAPIMonitorApdexTarget
		}
		if len(updateScriptAPIMonitorPublicLocations) > 0 {
			input.Locations = synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public: updateScriptAPIMonitorPublicLocations,
			}
		}
		if updateScriptAPIMonitorRuntimeType != "" || updateScriptAPIMonitorRuntimeVersion != "" || updateScriptAPIMonitorScriptLanguage != "" {
			input.Runtime = &synthetics.SyntheticsRuntimeInput{
				RuntimeType:        updateScriptAPIMonitorRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(updateScriptAPIMonitorRuntimeVersion),
				ScriptLanguage:     updateScriptAPIMonitorScriptLanguage,
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsUpdateScriptAPIMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(updateScriptAPIMonitorGUID),
			input,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateScriptAPIMonitor)

	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorGUID, "guid", "", "The GUID of the Synthetics Script API monitor to update")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorName, "name", "", "The name of the monitor")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES, EVERY_HOUR)")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorScript, "script", "", "The script that the monitor runs")
	CmdUpdateScriptAPIMonitor.Flags().Float64Var(&updateScriptAPIMonitorApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdUpdateScriptAPIMonitor.Flags().StringSliceVar(&updateScriptAPIMonitorPublicLocations, "publicLocations", []string{}, "Public locations from which the monitor runs")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorRuntimeType, "runtimeType", "", "The runtime type for the monitor")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorRuntimeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorScriptLanguage, "scriptLanguage", "", "The scripting language used by the monitor")

	utils.LogIfError(CmdUpdateScriptAPIMonitor.MarkFlagRequired("guid"))
}
