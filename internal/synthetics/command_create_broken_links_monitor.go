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
	createBrokenLinksName        string
	createBrokenLinksPeriod      string
	createBrokenLinksStatus      string
	createBrokenLinksURI         string
	createBrokenLinksApdexTarget float64
	createBrokenLinksPublic      []string
	createBrokenLinksPrivate     []string
)

var CmdCreateBrokenLinksMonitor = &cobra.Command{
	Use:     "create-broken-links-monitor",
	Short:   "Create a New Relic Synthetics Broken Links monitor",
	Long:    "Create a New Relic Synthetics Broken Links monitor for the specified account.",
	Example: `newrelic synthetics create-broken-links-monitor --name my-monitor --period EVERY_10_MINUTES --status ENABLED --uri https://example.com`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateBrokenLinksMonitorInput{
			Name:        createBrokenLinksName,
			Period:      synthetics.SyntheticsMonitorPeriod(createBrokenLinksPeriod),
			Status:      synthetics.SyntheticsMonitorStatus(createBrokenLinksStatus),
			Uri:         createBrokenLinksURI,
			ApdexTarget: createBrokenLinksApdexTarget,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  createBrokenLinksPublic,
				Private: createBrokenLinksPrivate,
			},
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateBrokenLinksMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateBrokenLinksMonitor)

	CmdCreateBrokenLinksMonitor.Flags().StringVar(&createBrokenLinksName, "name", "", "The name of the Broken Links monitor")
	CmdCreateBrokenLinksMonitor.Flags().StringVar(&createBrokenLinksPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_10_MINUTES)")
	CmdCreateBrokenLinksMonitor.Flags().StringVar(&createBrokenLinksStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateBrokenLinksMonitor.Flags().StringVar(&createBrokenLinksURI, "uri", "", "The URI the monitor runs against")
	CmdCreateBrokenLinksMonitor.Flags().Float64Var(&createBrokenLinksApdexTarget, "apdexTarget", 0, "The Apdex target for the monitor (optional)")
	CmdCreateBrokenLinksMonitor.Flags().StringSliceVar(&createBrokenLinksPublic, "public", []string{}, "Public locations from which the monitor runs (optional)")
	CmdCreateBrokenLinksMonitor.Flags().StringSliceVar(&createBrokenLinksPrivate, "private", []string{}, "Private locations from which the monitor runs (optional)")

	utils.LogIfError(CmdCreateBrokenLinksMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateBrokenLinksMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateBrokenLinksMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateBrokenLinksMonitor.MarkFlagRequired("uri"))
}
