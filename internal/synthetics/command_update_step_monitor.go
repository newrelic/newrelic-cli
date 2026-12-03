package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var (
	updateStepMonitorGUID       string
	updateStepMonitorName       string
	updateStepMonitorPeriod     string
	updateStepMonitorStatus     string
	updateStepMonitorLocPublic  []string
	updateStepMonitorLocPrivate []string
)

var CmdUpdateStepMonitor = &cobra.Command{
	Use:     "update-step-monitor",
	Short:   "Update a New Relic Synthetics step monitor",
	Long:    "Update a New Relic Synthetics step monitor by GUID.",
	Example: `newrelic synthetics update-step-monitor --guid <monitorGUID> --name "My Step Monitor" --period EVERY_5_MINUTES --status ENABLED`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := synthetics.SyntheticsUpdateStepMonitorInput{}

		if updateStepMonitorName != "" {
			input.Name = updateStepMonitorName
		}
		if updateStepMonitorPeriod != "" {
			input.Period = synthetics.SyntheticsMonitorPeriod(updateStepMonitorPeriod)
		}
		if updateStepMonitorStatus != "" {
			input.Status = synthetics.SyntheticsMonitorStatus(updateStepMonitorStatus)
		}
		if len(updateStepMonitorLocPublic) > 0 || len(updateStepMonitorLocPrivate) > 0 {
			var privateInputs []synthetics.SyntheticsPrivateLocationInput
			for _, p := range updateStepMonitorLocPrivate {
				privateInputs = append(privateInputs, synthetics.SyntheticsPrivateLocationInput{GUID: p})
			}
			input.Locations = synthetics.SyntheticsScriptedMonitorLocationsInput{
				Public:  updateStepMonitorLocPublic,
				Private: privateInputs,
			}
		}

		result, err := client.NRClient.Synthetics.SyntheticsUpdateStepMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(updateStepMonitorGUID),
			input,
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateStepMonitor)

	CmdUpdateStepMonitor.Flags().StringVar(&updateStepMonitorGUID, "guid", "", "The GUID of the step monitor to update")
	CmdUpdateStepMonitor.Flags().StringVar(&updateStepMonitorName, "name", "", "The name of the step monitor")
	CmdUpdateStepMonitor.Flags().StringVar(&updateStepMonitorPeriod, "period", "", "The interval at which the monitor runs (e.g. EVERY_5_MINUTES)")
	CmdUpdateStepMonitor.Flags().StringVar(&updateStepMonitorStatus, "status", "", "The run state of the monitor (ENABLED or DISABLED)")
	CmdUpdateStepMonitor.Flags().StringSliceVar(&updateStepMonitorLocPublic, "publicLocations", []string{}, "Public locations from which the monitor runs")
	CmdUpdateStepMonitor.Flags().StringSliceVar(&updateStepMonitorLocPrivate, "privateLocations", []string{}, "Private location GUIDs from which the monitor runs")

	utils.LogIfError(CmdUpdateStepMonitor.MarkFlagRequired("guid"))
}
