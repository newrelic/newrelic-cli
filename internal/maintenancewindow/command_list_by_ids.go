package maintenancewindow

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	listIDs []string
)

var CmdMaintenanceWindowListByIds = &cobra.Command{
	Use:   "list-by-ids",
	Short: "List maintenancewindow",
	Long:  `List maintenancewindow via the New Relic API.`,
	Example: `# List maintenancewindow
newrelic maintenancewindow list

# List with --iDs
newrelic maintenancewindow list --iDs value1,value2`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.MaintenanceWindow.GetListByIdsWithContext(utils.SignalCtx, listIDs)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdMaintenanceWindowListByIds)
	CmdMaintenanceWindowListByIds.Flags().StringSliceVar(&listIDs, "iDs", nil, "iDs")
}
