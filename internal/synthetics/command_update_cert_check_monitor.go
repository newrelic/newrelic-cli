package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateCertCheckGUID               string
	updateCertCheckApdexTarget        float64
	updateCertCheckDomain             string
	updateCertCheckLocationsPublic    []string
	updateCertCheckLocationsPrivate   []string
	updateCertCheckName               string
	updateCertCheckNumberDaysToFail   int
	updateCertCheckPeriod             string
	updateCertCheckStatus             string
	updateCertCheckRuntimeType        string
	updateCertCheckRuntimeTypeVersion string
)

var CmdUpdateCertCheckMonitor = &cobra.Command{
	Use:     "update-cert-check-monitor",
	Short:   "Update a New Relic Synthetics Cert Check monitor",
	Long:    "Update a New Relic Synthetics Cert Check monitor with the specified configuration.",
	Example: `newrelic synthetics update-cert-check-monitor --guid <monitorGUID> --name my-cert-monitor --domain example.com --numberDaysToFailBeforeCertExpires 30 --period EVERY_6_HOURS --status ENABLED`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateCertCheckMonitorInput{
			ApdexTarget: updateCertCheckApdexTarget,
			Domain:      updateCertCheckDomain,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  updateCertCheckLocationsPublic,
				Private: updateCertCheckLocationsPrivate,
			},
			Name:                              updateCertCheckName,
			NumberDaysToFailBeforeCertExpires: updateCertCheckNumberDaysToFail,
			Period:                            synthetics.SyntheticsMonitorPeriod(updateCertCheckPeriod),
			Status:                            synthetics.SyntheticsMonitorStatus(updateCertCheckStatus),
		}

		if updateCertCheckRuntimeType != "" || updateCertCheckRuntimeTypeVersion != "" {
			input.Runtime = &synthetics.SyntheticsExtendedTypeMonitorRuntimeInput{
				RuntimeType:        updateCertCheckRuntimeType,
				RuntimeTypeVersion: synthetics.SemVer(updateCertCheckRuntimeTypeVersion),
			}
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

	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckGUID, "guid", "", "The GUID of the Cert Check monitor to update")
	CmdUpdateCertCheckMonitor.Flags().Float64Var(&updateCertCheckApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckDomain, "domain", "", "The domain of the host that will have its certificate checked")
	CmdUpdateCertCheckMonitor.Flags().StringSliceVar(&updateCertCheckLocationsPublic, "locationsPublic", []string{}, "Public locations from which the monitor will run")
	CmdUpdateCertCheckMonitor.Flags().StringSliceVar(&updateCertCheckLocationsPrivate, "locationsPrivate", []string{}, "Private locations from which the monitor will run")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckName, "name", "", "The human readable identifier for the monitor")
	CmdUpdateCertCheckMonitor.Flags().IntVar(&updateCertCheckNumberDaysToFail, "numberDaysToFailBeforeCertExpires", 0, "The desired number of remaining days until the certificate expires to trigger a monitor failure")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_MINUTE, EVERY_5_MINUTES, EVERY_HOUR)")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckRuntimeType, "runtimeType", "", "The runtime type for the monitor")
	CmdUpdateCertCheckMonitor.Flags().StringVar(&updateCertCheckRuntimeTypeVersion, "runtimeTypeVersion", "", "The runtime type version for the monitor")

	utils.LogIfError(CmdUpdateCertCheckMonitor.MarkFlagRequired("guid"))
}
