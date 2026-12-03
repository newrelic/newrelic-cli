package synthetics

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/synthetics"
)

var deleteMonitorGUID string

var CmdDeleteMonitor = &cobra.Command{
	Use:     "delete-monitor",
	Short:   "Delete a New Relic Synthetics monitor",
	Long:    "Delete a New Relic Synthetics monitor by its entity GUID.",
	Example: "newrelic synthetics delete-monitor --guid <monitorGUID>",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Synthetics.SyntheticsDeleteMonitorWithContext(
			utils.SignalCtx,
			synthetics.EntityGUID(deleteMonitorGUID),
		)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDeleteMonitor)
	CmdDeleteMonitor.Flags().StringVarP(&deleteMonitorGUID, "guid", "g", "", "The entity GUID of the Synthetics monitor to delete")
	utils.LogIfError(CmdDeleteMonitor.MarkFlagRequired("guid"))
}
