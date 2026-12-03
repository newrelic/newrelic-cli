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
	certCheckName             string
	certCheckDomain           string
	certCheckNumberDaysToFail int
	certCheckPeriod           string
	certCheckStatus           string
	certCheckApdexTarget      float64
	certCheckLocationsPublic  []string
	certCheckLocationsPrivate []string
)

var CmdCreateCertCheckMonitor = &cobra.Command{
	Use:   "create-cert-check-monitor",
	Short: "Create a New Relic Synthetics cert check monitor",
	Long:  "Create a New Relic Synthetics cert check monitor to verify SSL certificate expiration for a domain.",
	Example: `newrelic synthetics create-cert-check-monitor --name my-cert-monitor --domain example.com --numberDaysToFailBeforeCertExpires 30 --period EVERY_DAY --status ENABLED
  newrelic synthetics create-cert-check-monitor --name my-cert-monitor --domain example.com --numberDaysToFailBeforeCertExpires 14 --period EVERY_HOUR --status ENABLED --locationsPublic AWS_US_EAST_1`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateCertCheckMonitorInput{
			Name:                              certCheckName,
			Domain:                            certCheckDomain,
			NumberDaysToFailBeforeCertExpires: certCheckNumberDaysToFail,
			Period:                            synthetics.SyntheticsMonitorPeriod(certCheckPeriod),
			Status:                            synthetics.SyntheticsMonitorStatus(certCheckStatus),
			ApdexTarget:                       certCheckApdexTarget,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  certCheckLocationsPublic,
				Private: certCheckLocationsPrivate,
			},
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateCertCheckMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateCertCheckMonitor)

	CmdCreateCertCheckMonitor.Flags().StringVar(&certCheckName, "name", "", "The name of the cert check monitor")
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("name"))

	CmdCreateCertCheckMonitor.Flags().StringVar(&certCheckDomain, "domain", "", "The domain of the host to check the certificate for")
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("domain"))

	CmdCreateCertCheckMonitor.Flags().IntVar(&certCheckNumberDaysToFail, "numberDaysToFailBeforeCertExpires", 0, "The number of days before certificate expiration to trigger a monitor failure")
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("numberDaysToFailBeforeCertExpires"))

	CmdCreateCertCheckMonitor.Flags().StringVar(&certCheckPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_MINUTE, EVERY_5_MINUTES, EVERY_HOUR, EVERY_DAY)")
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("period"))

	CmdCreateCertCheckMonitor.Flags().StringVar(&certCheckStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("status"))

	CmdCreateCertCheckMonitor.Flags().Float64Var(&certCheckApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdCreateCertCheckMonitor.Flags().StringSliceVar(&certCheckLocationsPublic, "locationsPublic", []string{}, "Public locations from which the monitor runs")
	CmdCreateCertCheckMonitor.Flags().StringSliceVar(&certCheckLocationsPrivate, "locationsPrivate", []string{}, "Private locations from which the monitor runs")
}
