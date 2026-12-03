package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateSimpleMonitorGUID                   string
	updateSimpleMonitorName                   string
	updateSimpleMonitorPeriod                 string
	updateSimpleMonitorStatus                 string
	updateSimpleMonitorUri                    string
	updateSimpleMonitorApdexTarget            float64
	updateSimpleMonitorLocationsPublic        []string
	updateSimpleMonitorLocationsPrivate       []string
	updateSimpleMonitorResponseValidationText string
)

var CmdUpdateSimpleMonitor = &cobra.Command{
	Use:   "update-simple-monitor",
	Short: "Update a New Relic Synthetics simple (ping) monitor",
	Long:  "Update a New Relic Synthetics simple (ping) monitor by GUID.",
	Example: `newrelic synthetics update-simple-monitor --guid <monitorGUID> --name my-monitor --period EVERY_5_MINUTES --status ENABLED --uri https://example.com
  newrelic synthetics update-simple-monitor --guid <monitorGUID> --name my-monitor --uri https://example.com --locationsPublic AWS_US_EAST_1`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateSimpleMonitorInput{
			Name:        updateSimpleMonitorName,
			Period:      synthetics.SyntheticsMonitorPeriod(updateSimpleMonitorPeriod),
			Status:      synthetics.SyntheticsMonitorStatus(updateSimpleMonitorStatus),
			Uri:         updateSimpleMonitorUri,
			ApdexTarget: updateSimpleMonitorApdexTarget,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  updateSimpleMonitorLocationsPublic,
				Private: updateSimpleMonitorLocationsPrivate,
			},
			AdvancedOptions: synthetics.SyntheticsSimpleMonitorAdvancedOptionsInput{
				ResponseValidationText: updateSimpleMonitorResponseValidationText,
			},
		}

		result, err := client.NRClient.Synthetics.SyntheticsUpdateSimpleMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(updateSimpleMonitorGUID),
			input,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateSimpleMonitor)

	CmdUpdateSimpleMonitor.Flags().StringVar(&updateSimpleMonitorGUID, "guid", "", "The GUID of the simple monitor to update")
	CmdUpdateSimpleMonitor.Flags().StringVar(&updateSimpleMonitorName, "name", "", "The name of the monitor")
	CmdUpdateSimpleMonitor.Flags().StringVar(&updateSimpleMonitorPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdUpdateSimpleMonitor.Flags().StringVar(&updateSimpleMonitorStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateSimpleMonitor.Flags().StringVar(&updateSimpleMonitorUri, "uri", "", "The URI the monitor runs against")
	CmdUpdateSimpleMonitor.Flags().Float64Var(&updateSimpleMonitorApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdUpdateSimpleMonitor.Flags().StringSliceVar(&updateSimpleMonitorLocationsPublic, "locationsPublic", []string{}, "Public locations from which the monitor runs")
	CmdUpdateSimpleMonitor.Flags().StringSliceVar(&updateSimpleMonitorLocationsPrivate, "locationsPrivate", []string{}, "Private locations from which the monitor runs")
	CmdUpdateSimpleMonitor.Flags().StringVar(&updateSimpleMonitorResponseValidationText, "responseValidationText", "", "Validation text for the monitor to search for at the given URI")

	utils.LogIfError(CmdUpdateSimpleMonitor.MarkFlagRequired("guid"))
}
