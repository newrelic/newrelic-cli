package maintenancewindow

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	upcomingOccurrencesID string
)

var CmdMaintenanceWindowUpcomingOccurrences = &cobra.Command{
	Use:   "upcoming-occurrences",
	Short: "List upcoming occurrences of a maintenance window",
	Long:  "List upcoming occurrences of a maintenance window via the New Relic API.",
	Example: `# List upcoming occurrences of a maintenance window
newrelic maintenancewindow upcoming-occurrences --id value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.MaintenanceWindow.GetListByIdsWithContext(utils.SignalCtx, []string{upcomingOccurrencesID})
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdMaintenanceWindowUpcomingOccurrences)
	CmdMaintenanceWindowUpcomingOccurrences.Flags().StringVar(&upcomingOccurrencesID, "id", "", "ID of the maintenance window")
	utils.LogIfError(CmdMaintenanceWindowUpcomingOccurrences.MarkFlagRequired("id"))
}
