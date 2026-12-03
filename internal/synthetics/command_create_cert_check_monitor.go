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
	certCheckPeriod           string
	certCheckStatus           string
	certCheckNumberDaysToFail int
	certCheckApdexTarget      float64
	certCheckLocationsPublic  []string
	certCheckLocationsPrivate []string
)

var CmdCreateCertCheckMonitor = &cobra.Command{
	Use:   "create-cert-check-monitor",
	Short: "Create a New Relic Synthetics cert check monitor",
	Long:  "Create a New Relic Synthetics cert check monitor to verify SSL certificate expiration.",
	Example: `newrelic synthetics create-cert-check-monitor --name my-cert-monitor --domain example.com --period EVERY_DAY --status ENABLED --numberDaysToFailBeforeCertExpires 30
  newrelic synthetics create-cert-check-monitor --name my-cert-monitor --domain example.com --period EVERY_HOUR --status ENABLED --numberDaysToFailBeforeCertExpires 14 --locationsPublic AWS_US_EAST_1`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateCertCheckMonitorInput{
			Name:                              certCheckName,
			Domain:                            certCheckDomain,
			Period:                            synthetics.SyntheticsMonitorPeriod(certCheckPeriod),
			Status:                            synthetics.SyntheticsMonitorStatus(certCheckStatus),
			NumberDaysToFailBeforeCertExpires: certCheckNumberDaysToFail,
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
	CmdCreateCertCheckMonitor.Flags().StringVar(&certCheckDomain, "domain", "", "The domain of the host whose certificate will be checked")
	CmdCreateCertCheckMonitor.Flags().StringVar(&certCheckPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_MINUTE, EVERY_5_MINUTES, EVERY_HOUR, EVERY_DAY)")
	CmdCreateCertCheckMonitor.Flags().StringVar(&certCheckStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateCertCheckMonitor.Flags().IntVar(&certCheckNumberDaysToFail, "numberDaysToFailBeforeCertExpires", 0, "The number of days before certificate expiration to trigger a monitor failure")
	CmdCreateCertCheckMonitor.Flags().Float64Var(&certCheckApdexTarget, "apdexTarget", 0, "The Apdex target for the monitor (optional)")
	CmdCreateCertCheckMonitor.Flags().StringSliceVar(&certCheckLocationsPublic, "locationsPublic", []string{}, "Public locations from which the monitor runs (optional)")
	CmdCreateCertCheckMonitor.Flags().StringSliceVar(&certCheckLocationsPrivate, "locationsPrivate", []string{}, "Private locations from which the monitor runs (optional)")

	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("domain"))
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateCertCheckMonitor.MarkFlagRequired("numberDaysToFailBeforeCertExpires"))
}
