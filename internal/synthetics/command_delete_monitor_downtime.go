package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var deleteMonitorDowntimeGUID string

var CmdDeleteMonitorDowntime = &cobra.Command{
	Use:     "delete-monitor-downtime",
	Short:   "Delete a Synthetics monitor downtime",
	Long:    "Delete a Synthetics monitor downtime by its entity GUID.",
	Example: "newrelic synthetics delete-monitor-downtime --guid <monitorDowntimeGUID>",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.SyntheticsDeleteMonitorDowntimeWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(deleteMonitorDowntimeGUID),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDeleteMonitorDowntime)
	CmdDeleteMonitorDowntime.Flags().StringVarP(&deleteMonitorDowntimeGUID, "guid", "g", "", "The entity GUID of the monitor downtime to delete")
	utils.LogIfError(CmdDeleteMonitorDowntime.MarkFlagRequired("guid"))
}
