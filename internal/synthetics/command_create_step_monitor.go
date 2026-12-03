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
	stepMonitorName      string
	stepMonitorPeriod    string
	stepMonitorStatus    string
	stepPublicLocations  []string
	stepPrivateLocations []string
)

var CmdCreateStepMonitor = &cobra.Command{
	Use:     "create-step-monitor",
	Short:   "Create a New Relic Synthetics step monitor",
	Long:    "Create a New Relic Synthetics step monitor in the specified account.",
	Example: `newrelic synthetics create-step-monitor --name my-step-monitor --period EVERY_5_MINUTES --status ENABLED --publicLocations "AWS_US_EAST_1"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.GetActiveProfileAccountID()

		input := synthetics.SyntheticsCreateStepMonitorInput{
			Name:   stepMonitorName,
			Period: synthetics.SyntheticsMonitorPeriod(stepMonitorPeriod),
			Status: synthetics.SyntheticsMonitorStatus(stepMonitorStatus),
			Locations: synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public: stepPublicLocations,
			},
		}

		if len(stepPrivateLocations) > 0 {
			var privLocs []synthetics.SyntheticsPrivateLocationInput
			for _, guid := range stepPrivateLocations {
				privLocs = append(privLocs, synthetics.SyntheticsPrivateLocationInput{
					GUID: guid,
				})
			}
			input.Locations.Private = privLocs
		}

		result, err := client.NRClient.Synthetics.SyntheticsCreateStepMonitorWithContext(utils.SignalCtx, accountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreateStepMonitor)

	CmdCreateStepMonitor.Flags().StringVarP(&stepMonitorName, "name", "n", "", "The name of the step monitor")
	CmdCreateStepMonitor.Flags().StringVarP(&stepMonitorPeriod, "period", "p", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES, EVERY_HOUR)")
	CmdCreateStepMonitor.Flags().StringVarP(&stepMonitorStatus, "status", "s", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdCreateStepMonitor.Flags().StringSliceVar(&stepPublicLocations, "publicLocations", []string{}, "Public locations from which the monitor runs")
	CmdCreateStepMonitor.Flags().StringSliceVar(&stepPrivateLocations, "privateLocations", []string{}, "Private location GUIDs from which the monitor runs")

	utils.LogIfError(CmdCreateStepMonitor.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreateStepMonitor.MarkFlagRequired("period"))
	utils.LogIfError(CmdCreateStepMonitor.MarkFlagRequired("status"))
}
