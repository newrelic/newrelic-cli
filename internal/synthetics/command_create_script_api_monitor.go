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
	scriptAPIMonitorName            string
	scriptAPIMonitorPeriod          string
	scriptAPIMonitorStatus          string
	scriptAPIMonitorScript          string
	scriptAPIMonitorPublicLocations []string
	scriptAPIMonitorApdexTarget     float64
	scriptAPIMonitorRuntimeType     string
	scriptAPIMonitorRuntimeVersion  string
	scriptAPIMonitorScriptLanguage  string
)

var CmdCreateScriptAPIMonitor = &cobra.Command{
	Use:   "create-script-api-monitor",
	Short: "Create a New Relic Synthetics scripted API monitor",
	Long:  "Create a New Relic Synthetics scripted API monitor using the NerdGraph API.",
	Example: `newrelic synthetics create-script-api-monitor --name my-api-monitor --period EVERY_5_MINUTES --status ENABLED --script "console.log('hello')" --publicLocations "AWS_US_EAST_1"
newrelic synthetics create-script-api-monitor --name my-api-monitor --period EVERY_10_MINUTES --status ENABLED --script "console.log('hello')" --publicLocations "AWS_US_EAST_1" --runtimeType NODE_API --runtimeTypeVersion 16.10.0`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateScriptAPIMonitorInput{
			Name:   scriptAPIMonitorName,
			Period: synthetics.SyntheticsMonitorPeriod(scriptAPIMonitorPeriod),
			Status: synthetics.SyntheticsMonitorStatus(scriptAPIMonitorStatus),
			Script: scriptAPIMonitorScript,
			Locations: synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public: scriptAPIMonitorPublicLocations,
			},
			ApdexTarget: scriptAPIMonitorApdexTarget,
		}

		if scriptAPIMonitorRuntimeType != "" || scriptAPIMonitorRuntimeVersion != "" || scriptAPIMonitorScriptLanguage != "" {
			input.Runtime = &synthetics.SyntheticsRuntimeInput{
				RuntimeType:        scriptAPIMonitorRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(scriptAPIMonitorRuntimeVersion),
				ScriptLanguage:     scriptAPIMonitorScriptLanguage,
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateScriptAPIMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateScriptAPIMonitor)

	CmdCreateScriptAPIMonitor.Flags().StringVar(&scriptAPIMonitorName, "name", "", "The name of the scripted API monitor")
	CmdCreateScriptAPIMonitor.Flags().StringVar(&scriptAPIMonitorPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdCreateScriptAPIMonitor.Flags().StringVar(&scriptAPIMonitorStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateScriptAPIMonitor.Flags().StringVar(&scriptAPIMonitorScript, "script", "", "The script content the monitor runs")
	CmdCreateScriptAPIMonitor.Flags().StringSliceVar(&scriptAPIMonitorPublicLocations, "publicLocations", []string{}, "Public locations from which the monitor runs (e.g. AWS_US_EAST_1)")
	CmdCreateScriptAPIMonitor.Flags().Float64Var(&scriptAPIMonitorApdexTarget, "apdexTarget", 0, "The Apdex target for the monitor (optional)")
	CmdCreateScriptAPIMonitor.Flags().StringVar(&scriptAPIMonitorRuntimeType, "runtimeType", "", "The runtime type for the monitor (optional, e.g. NODE_API)")
	CmdCreateScriptAPIMonitor.Flags().StringVar(&scriptAPIMonitorRuntimeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor (optional, e.g. 16.10.0)")
	CmdCreateScriptAPIMonitor.Flags().StringVar(&scriptAPIMonitorScriptLanguage, "scriptLanguage", "", "The scripting language for the monitor (optional, e.g. JAVASCRIPT)")

	utils.LogIfError(CmdCreateScriptAPIMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateScriptAPIMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateScriptAPIMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateScriptAPIMonitor.MarkFlagRequired("script"))
}
