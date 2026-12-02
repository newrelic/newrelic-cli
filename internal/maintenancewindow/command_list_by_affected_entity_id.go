package maintenancewindow

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	listAffectedEntityId string
)

var CmdMaintenanceWindowListByAffectedEntityId = &cobra.Command{
	Use:   "list-by-affected-entity-id",
	Short: "List maintenancewindow",
	Long:  `List maintenancewindow via the New Relic API.`,
	Example: `# List maintenancewindow
newrelic maintenancewindow list

# List with --affectedEntityId
newrelic maintenancewindow list --affectedEntityId value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.MaintenanceWindow.GetListByAffectedEntityIdWithContext(utils.SignalCtx, listAffectedEntityId)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdMaintenanceWindowListByAffectedEntityId)
	CmdMaintenanceWindowListByAffectedEntityId.Flags().StringVar(&listAffectedEntityId, "affectedEntityId", "", "affectedEntityId")
	utils.LogIfError(CmdMaintenanceWindowListByAffectedEntityId.MarkFlagRequired("affectedEntityId"))
}
