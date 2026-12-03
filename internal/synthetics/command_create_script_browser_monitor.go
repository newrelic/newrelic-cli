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
	scriptBrowserName               string
	scriptBrowserPeriod             string
	scriptBrowserStatus             string
	scriptBrowserScript             string
	scriptBrowserPublicLocations    []string
	scriptBrowserPrivateLocations   []string
	scriptBrowserRuntimeType        string
	scriptBrowserRuntimeTypeVersion string
	scriptBrowserScriptLanguage     string
)

var CmdCreateScriptBrowserMonitor = &cobra.Command{
	Use:     "create-script-browser-monitor",
	Short:   "Create a New Relic Synthetics Script Browser monitor",
	Long:    "Create a New Relic Synthetics Script Browser monitor with the specified configuration.",
	Example: `newrelic synthetics create-script-browser-monitor --name my-monitor --period EVERY_10_MINUTES --status ENABLED --script "var assert = require('assert');" --publicLocations "AWS_US_EAST_1"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateScriptBrowserMonitorInput{
			Name:   scriptBrowserName,
			Period: synthetics.SyntheticsMonitorPeriod(scriptBrowserPeriod),
			Status: synthetics.SyntheticsMonitorStatus(scriptBrowserStatus),
			Script: scriptBrowserScript,
			Locations: synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public: scriptBrowserPublicLocations,
			},
		}

		if len(scriptBrowserPrivateLocations) > 0 {
			for _, pl := range scriptBrowserPrivateLocations {
				input.Locations.Private = append(input.Locations.Private, synthetics.SyntheticsPrivateLocationInput{
					GUID: pl,
				})
			}
		}

		if scriptBrowserRuntimeType != "" || scriptBrowserRuntimeTypeVersion != "" || scriptBrowserScriptLanguage != "" {
			input.Runtime = &synthetics.SyntheticsRuntimeInput{
				RuntimeType:        scriptBrowserRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(scriptBrowserRuntimeTypeVersion),
				ScriptLanguage:     scriptBrowserScriptLanguage,
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateScriptBrowserMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateScriptBrowserMonitor)

	CmdCreateScriptBrowserMonitor.Flags().StringVar(&scriptBrowserName, "name", "", "The name of the Script Browser monitor")
	CmdCreateScriptBrowserMonitor.Flags().StringVar(&scriptBrowserPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_MINUTE, EVERY_5_MINUTES, EVERY_10_MINUTES, EVERY_15_MINUTES, EVERY_30_MINUTES, EVERY_HOUR, EVERY_6_HOURS, EVERY_12_HOURS, EVERY_DAY)")
	CmdCreateScriptBrowserMonitor.Flags().StringVar(&scriptBrowserStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateScriptBrowserMonitor.Flags().StringVar(&scriptBrowserScript, "script", "", "The script content for the Script Browser monitor")
	CmdCreateScriptBrowserMonitor.Flags().StringSliceVar(&scriptBrowserPublicLocations, "publicLocations", []string{}, "Public locations from which the monitor runs (e.g. AWS_US_EAST_1)")
	CmdCreateScriptBrowserMonitor.Flags().StringSliceVar(&scriptBrowserPrivateLocations, "privateLocations", []string{}, "Private location GUIDs from which the monitor runs")
	CmdCreateScriptBrowserMonitor.Flags().StringVar(&scriptBrowserRuntimeType, "runtimeType", "", "The runtime type for the monitor (e.g. CHROME_BROWSER)")
	CmdCreateScriptBrowserMonitor.Flags().StringVar(&scriptBrowserRuntimeTypeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor (e.g. 100)")
	CmdCreateScriptBrowserMonitor.Flags().StringVar(&scriptBrowserScriptLanguage, "scriptLanguage", "", "The scripting language used by the monitor")

	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateScriptBrowserMonitor.MarkFlagRequired("script"))
}
