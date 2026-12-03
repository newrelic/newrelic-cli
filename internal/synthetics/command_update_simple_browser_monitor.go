package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateSimpleBrowserGUID               string
	updateSimpleBrowserName               string
	updateSimpleBrowserPeriod             string
	updateSimpleBrowserStatus             string
	updateSimpleBrowserUri                string
	updateSimpleBrowserLocationsPublic    []string
	updateSimpleBrowserLocationsPrivate   []string
	updateSimpleBrowserApdexTarget        float64
	updateSimpleBrowserRuntimeType        string
	updateSimpleBrowserRuntimeTypeVersion string
	updateSimpleBrowserScriptLanguage     string
	updateSimpleBrowserResponseValidation string
)

var CmdUpdateSimpleBrowserMonitor = &cobra.Command{
	Use:   "update-simple-browser-monitor",
	Short: "Update a New Relic Synthetics Simple Browser monitor",
	Long:  "Update a New Relic Synthetics Simple Browser monitor by GUID.",
	Example: `newrelic synthetics update-simple-browser-monitor --guid <monitorGUID> --name "My Monitor" --period EVERY_5_MINUTES --status ENABLED --uri https://example.com
  newrelic synthetics update-simple-browser-monitor --guid <monitorGUID> --name "My Monitor" --locationsPublic AWS_US_EAST_1`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateSimpleBrowserMonitorInput{
			Name:   updateSimpleBrowserName,
			Period: synthetics.SyntheticsMonitorPeriod(updateSimpleBrowserPeriod),
			Status: synthetics.SyntheticsMonitorStatus(updateSimpleBrowserStatus),
			Uri:    updateSimpleBrowserUri,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  updateSimpleBrowserLocationsPublic,
				Private: updateSimpleBrowserLocationsPrivate,
			},
			ApdexTarget: updateSimpleBrowserApdexTarget,
		}

		if updateSimpleBrowserRuntimeType != "" || updateSimpleBrowserRuntimeTypeVersion != "" || updateSimpleBrowserScriptLanguage != "" {
			input.Runtime = &synthetics.SyntheticsRuntimeInput{
				RuntimeType:        updateSimpleBrowserRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(updateSimpleBrowserRuntimeTypeVersion),
				ScriptLanguage:     updateSimpleBrowserScriptLanguage,
			}
		}

		if updateSimpleBrowserResponseValidation != "" {
			input.AdvancedOptions = synthetics.SyntheticsSimpleBrowserMonitorAdvancedOptionsInput{
				ResponseValidationText: updateSimpleBrowserResponseValidation,
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsUpdateSimpleBrowserMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(updateSimpleBrowserGUID),
			input,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateSimpleBrowserMonitor)

	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserGUID, "guid", "", "The GUID of the Simple Browser monitor to update")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserName, "name", "", "The name of the monitor")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserUri, "uri", "", "The URI the monitor runs against")
	CmdUpdateSimpleBrowserMonitor.Flags().StringSliceVar(&updateSimpleBrowserLocationsPublic, "locationsPublic", []string{}, "Public locations from which the monitor runs")
	CmdUpdateSimpleBrowserMonitor.Flags().StringSliceVar(&updateSimpleBrowserLocationsPrivate, "locationsPrivate", []string{}, "Private locations from which the monitor runs")
	CmdUpdateSimpleBrowserMonitor.Flags().Float64Var(&updateSimpleBrowserApdexTarget, "apdexTarget", 0, "The Apdex target for the monitor")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserRuntimeType, "runtimeType", "", "The runtime type for the monitor")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserRuntimeTypeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserScriptLanguage, "scriptLanguage", "", "The script language for the monitor")
	CmdUpdateSimpleBrowserMonitor.Flags().StringVar(&updateSimpleBrowserResponseValidation, "responseValidationText", "", "Validation text for the monitor to search for at the given URI")

	utils.LogIfError(CmdUpdateSimpleBrowserMonitor.MarkFlagRequired("guid"))
}
