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
	simpleMonitorName               string
	simpleMonitorPeriod             string
	simpleMonitorStatus             string
	simpleMonitorURI                string
	simpleMonitorApdexTarget        float64
	simpleMonitorPublicLocations    []string
	simpleMonitorPrivateLocations   []string
	simpleMonitorResponseValidation string
)

var CmdCreateSimpleMonitor = &cobra.Command{
	Use:   "create-simple-monitor",
	Short: "Create a New Relic Synthetics simple (ping) monitor",
	Long:  "Create a New Relic Synthetics simple (ping) monitor for the given account.",
	Example: `newrelic synthetics create-simple-monitor --name my-monitor --period EVERY_5_MINUTES --status ENABLED --uri https://example.com --publicLocations "AWS_US_EAST_1"
newrelic synthetics create-simple-monitor --name my-monitor --period EVERY_10_MINUTES --status ENABLED --uri https://example.com --responseValidationText "OK"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateSimpleMonitorInput{
			Name:   simpleMonitorName,
			Period: synthetics.SyntheticsMonitorPeriod(simpleMonitorPeriod),
			Status: synthetics.SyntheticsMonitorStatus(simpleMonitorStatus),
			Uri:    simpleMonitorURI,
			Locations: synthetics.SyntheticsLocationsInput{
				Public:  simpleMonitorPublicLocations,
				Private: simpleMonitorPrivateLocations,
			},
			ApdexTarget: simpleMonitorApdexTarget,
			AdvancedOptions: synthetics.SyntheticsSimpleMonitorAdvancedOptionsInput{
				ResponseValidationText: simpleMonitorResponseValidation,
			},
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateSimpleMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateSimpleMonitor)

	CmdCreateSimpleMonitor.Flags().StringVar(&simpleMonitorName, "name", "", "The name of the simple monitor")
	CmdCreateSimpleMonitor.Flags().StringVar(&simpleMonitorPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdCreateSimpleMonitor.Flags().StringVar(&simpleMonitorStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateSimpleMonitor.Flags().StringVar(&simpleMonitorURI, "uri", "", "The URI the monitor runs against")
	CmdCreateSimpleMonitor.Flags().Float64Var(&simpleMonitorApdexTarget, "apdexTarget", 0, "The monitor's Apdex target used to populate SLA reports")
	CmdCreateSimpleMonitor.Flags().StringSliceVar(&simpleMonitorPublicLocations, "publicLocations", []string{}, "Public locations from which the monitor runs")
	CmdCreateSimpleMonitor.Flags().StringSliceVar(&simpleMonitorPrivateLocations, "privateLocations", []string{}, "Private locations from which the monitor runs")
	CmdCreateSimpleMonitor.Flags().StringVar(&simpleMonitorResponseValidation, "responseValidationText", "", "Validation text for the monitor to search for at the given URI")

	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("status"))
	utils.LogIfError(CmdCreateSimpleMonitor.MarkFlagRequired("uri"))
}
