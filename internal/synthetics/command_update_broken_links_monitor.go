package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateBrokenLinksGUID               string
	updateBrokenLinksName               string
	updateBrokenLinksURI                string
	updateBrokenLinksPeriod             string
	updateBrokenLinksStatus             string
	updateBrokenLinksApdexTarget        float64
	updateBrokenLinksPublicLocations    []string
	updateBrokenLinksPrivateLocations   []string
	updateBrokenLinksRuntimeType        string
	updateBrokenLinksRuntimeTypeVersion string
)

var CmdUpdateBrokenLinksMonitor = &cobra.Command{
	Use:     "update-broken-links-monitor",
	Short:   "Update a New Relic Synthetics Broken Links monitor",
	Long:    "Update a New Relic Synthetics Broken Links monitor with the specified configuration.",
	Example: `newrelic synthetics update-broken-links-monitor --guid <monitorGUID> --name my-monitor --uri https://example.com --period EVERY_5_MINUTES --status ENABLED`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateBrokenLinksMonitorInput{
			Name:        updateBrokenLinksName,
			Uri:         updateBrokenLinksURI,
			Period:      synthetics.SyntheticsMonitorPeriod(updateBrokenLinksPeriod),
			Status:      synthetics.SyntheticsMonitorStatus(updateBrokenLinksStatus),
			ApdexTarget: updateBrokenLinksApdexTarget,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  updateBrokenLinksPublicLocations,
				Private: updateBrokenLinksPrivateLocations,
			},
		}

		if updateBrokenLinksRuntimeType != "" || updateBrokenLinksRuntimeTypeVersion != "" {
			input.Runtime = &synthetics.SyntheticsExtendedTypeMonitorRuntimeInput{
				RuntimeType:        updateBrokenLinksRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(updateBrokenLinksRuntimeTypeVersion),
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsUpdateBrokenLinksMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(updateBrokenLinksGUID),
			input,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateBrokenLinksMonitor)

	CmdUpdateBrokenLinksMonitor.Flags().StringVar(&updateBrokenLinksGUID, "guid", "", "The GUID of the Broken Links monitor to update")
	CmdUpdateBrokenLinksMonitor.Flags().StringVar(&updateBrokenLinksName, "name", "", "The name of the monitor")
	CmdUpdateBrokenLinksMonitor.Flags().StringVar(&updateBrokenLinksURI, "uri", "", "The URI the monitor runs against")
	CmdUpdateBrokenLinksMonitor.Flags().StringVar(&updateBrokenLinksPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdUpdateBrokenLinksMonitor.Flags().StringVar(&updateBrokenLinksStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateBrokenLinksMonitor.Flags().Float64Var(&updateBrokenLinksApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdUpdateBrokenLinksMonitor.Flags().StringSliceVar(&updateBrokenLinksPublicLocations, "publicLocations", []string{}, "Public locations from which the monitor runs")
	CmdUpdateBrokenLinksMonitor.Flags().StringSliceVar(&updateBrokenLinksPrivateLocations, "privateLocations", []string{}, "Private locations from which the monitor runs")
	CmdUpdateBrokenLinksMonitor.Flags().StringVar(&updateBrokenLinksRuntimeType, "runtimeType", "", "The runtime type for the monitor (e.g. NODE_API)")
	CmdUpdateBrokenLinksMonitor.Flags().StringVar(&updateBrokenLinksRuntimeTypeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor (e.g. 16.10)")

	utils.LogIfError(CmdUpdateBrokenLinksMonitor.MarkFlagRequired("guid"))
}
