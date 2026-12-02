package maintenancewindow

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteID string
)

var CmdMaintenanceWindowDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete maintenancewindow",
	Long:  `Delete maintenancewindow via the New Relic API.`,
	Example: `# Delete maintenancewindow
newrelic maintenancewindow delete

# Delete with --id
newrelic maintenancewindow delete --id value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.MaintenanceWindow.MaintenanceWindowDeleteWithContext(utils.SignalCtx, deleteID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdMaintenanceWindowDelete)
	CmdMaintenanceWindowDelete.Flags().StringVar(&deleteID, "id", "", "id")
	utils.LogIfError(CmdMaintenanceWindowDelete.MarkFlagRequired("id"))
}
