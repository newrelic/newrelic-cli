package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateScriptAPIMonitorGUID               string
	updateScriptAPIMonitorName               string
	updateScriptAPIMonitorPeriod             string
	updateScriptAPIMonitorStatus             string
	updateScriptAPIMonitorScript             string
	updateScriptAPIMonitorApdexTarget        float64
	updateScriptAPIMonitorLocationsPublic    []string
	updateScriptAPIMonitorLocationsPrivate   []string
	updateScriptAPIMonitorRuntimeType        string
	updateScriptAPIMonitorRuntimeTypeVersion string
	updateScriptAPIMonitorScriptLanguage     string
)

var CmdUpdateScriptAPIMonitor = &cobra.Command{
	Use:     "update-script-api-monitor",
	Short:   "Update a New Relic Synthetics Script API monitor",
	Long:    "Update a New Relic Synthetics Script API monitor with the specified configuration.",
	Example: `newrelic synthetics update-script-api-monitor --guid <monitorGUID> --name my-monitor --period EVERY_5_MINUTES --status ENABLED --script "console.log('hello')"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateScriptAPIMonitorInput{
			Name:        updateScriptAPIMonitorName,
			Period:      synthetics.SyntheticsMonitorPeriod(updateScriptAPIMonitorPeriod),
			Status:      synthetics.SyntheticsMonitorStatus(updateScriptAPIMonitorStatus),
			Script:      updateScriptAPIMonitorScript,
			ApdexTarget: updateScriptAPIMonitorApdexTarget,
			Locations: synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public: updateScriptAPIMonitorLocationsPublic,
			},
		}

		if updateScriptAPIMonitorRuntimeType != "" || updateScriptAPIMonitorRuntimeTypeVersion != "" || updateScriptAPIMonitorScriptLanguage != "" {
			input.Runtime = &synthetics.SyntheticsRuntimeInput{
				RuntimeType:        updateScriptAPIMonitorRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(updateScriptAPIMonitorRuntimeTypeVersion),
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

	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorGUID, "guid", "", "The GUID of the Script API monitor to update")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorName, "name", "", "The name of the monitor")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorScript, "script", "", "The script that the monitor runs")
	CmdUpdateScriptAPIMonitor.Flags().Float64Var(&updateScriptAPIMonitorApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdUpdateScriptAPIMonitor.Flags().StringSliceVar(&updateScriptAPIMonitorLocationsPublic, "locationsPublic", []string{}, "Public locations from which the monitor runs")
	CmdUpdateScriptAPIMonitor.Flags().StringSliceVar(&updateScriptAPIMonitorLocationsPrivate, "locationsPrivate", []string{}, "Private location GUIDs from which the monitor runs")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorRuntimeType, "runtimeType", "", "The runtime type for the monitor")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorRuntimeTypeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor")
	CmdUpdateScriptAPIMonitor.Flags().StringVar(&updateScriptAPIMonitorScriptLanguage, "scriptLanguage", "", "The scripting language used by the monitor")

	utils.LogIfError(CmdUpdateScriptAPIMonitor.MarkFlagRequired("guid"))
}
