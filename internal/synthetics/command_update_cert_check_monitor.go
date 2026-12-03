package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateCertCheckGUID             string
	updateCertCheckApdexTarget      float64
	updateCertCheckDomain           string
	updateCertCheckLocationsPrivate []string
	updateCertCheckLocationsPublic  []string
	updateCertCheckName             string
	updateCertCheckNumberDaysToFail int
	updateCertCheckPeriod           string
	updateCertCheckStatus           string
)

var CmdUpdateCertCheckMonitor = &cobra.Command{
	Use:     "update-cert-check-monitor",
	Short:   "Update a New Relic Synthetics cert check monitor",
	Long:    "Update a New Relic Synthetics cert check monitor by GUID.",
	Example: `newrelic synthetics update-cert-check-monitor --guid <monitorGUID> --name my-cert-monitor --domain example.com --period EVERY_6_HOURS --status ENABLED --numberDaysToFailBeforeCertExpires 30`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateCertCheckMonitorInput{
			ApdexTarget: updateCertCheckApdexTarget,
			Domain:      updateCertCheckDomain,
			Locations: synthetics.SyntheticsLocationsInput{
				Private: updateCertCheckLocationsPrivate,
				Public:  updateCertCheckLocationsPublic,
			},
			Name:                              updateCertCheckName,
			NumberDaysToFailBeforeCertExpires: updateCertCheckNumberDaysToFail,
			Period:                            synthetics.SyntheticsMonitorPeriod(updateCertCheckPeriod),
			Status:                            synthetics.SyntheticsMonitorStatus(updateCertCheckStatus),
		}

		result, err := client.NRClient.Synthetics.SyntheticsUpdateCertCheckMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(updateCertCheckGUID),
			input,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateCertCheckMonitor)

	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckGUID, "guid", "", "The GUID of the cert check monitor to update")
	CmdUpdateCertCheckMonitor.Flags().Float64Var(&updateCertCheckApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckDomain, "domain", "", "The domain of the host that will have its certificate checked")
	CmdUpdateCertCheckMonitor.Flags().StringSliceVar(&updateCertCheckLocationsPrivate, "locationsPrivate", []string{}, "Private locations from which the monitor will run")
	CmdUpdateCertCheckMonitor.Flags().StringSliceVar(&updateCertCheckLocationsPublic, "locationsPublic", []string{}, "Public locations from which the monitor will run")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckName, "name", "", "The human readable identifier for the monitor")
	CmdUpdateCertCheckMonitor.Flags().IntVar(&updateCertCheckNumberDaysToFail, "numberDaysToFailBeforeCertExpires", 0, "The desired number of remaining days until the certificate expires to trigger a monitor failure")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_MINUTE, EVERY_5_MINUTES, EVERY_HOUR)")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")

	utils.LogIfError(CmdUpdateCertCheckMonitor.MarkFlagRequired("guid"))
}
