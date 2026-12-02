package dashboard

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
	"github.com/newrelic/newrelic-client-go/v2/pkg/dashboards"
	"github.com/newrelic/newrelic-client-go/v2/pkg/entities"
)

var (
	updateGUID        string
	updateName        string
	updateDescription string
	updatePermissions string
)

var CmdDashboardUpdate = &cobra.Command{
	Use:   "update",
	Short: "Update a New Relic dashboard",
	Long:  "Update a New Relic dashboard with the specified GUID, name, and permissions.",
	Example: `newrelic dashboard update --guid MjUyMDUyOHxWSVp8REFTSEJPQVJEfDE2NTQ2ODc --name "My Updated Dashboard" --permissions PUBLIC_READ_WRITE
  newrelic dashboard update --guid MjUyMDUyOHxWSVp8REFTSEJPQVJEfDE2NTQ2ODc --name "My Dashboard" --permissions PRIVATE --description "Updated description"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := dashboards.DashboardInput{
			Name:        updateName,
			Description: updateDescription,
			Permissions: entities.DashboardPermissions(updatePermissions),
		}
		result, err := client.NRClient.Dashboards.DashboardUpdateWithContext(utils.SignalCtx, input, common.EntityGUID(updateGUID))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDashboardUpdate)
	CmdDashboardUpdate.Flags().StringVar(&updateGUID, "guid", "", "The GUID of the dashboard to update")
	CmdDashboardUpdate.Flags().StringVar(&updateName, "name", "", "The name of the dashboard")
	CmdDashboardUpdate.Flags().StringVar(&updateDescription, "description", "", "The description of the dashboard")
	CmdDashboardUpdate.Flags().StringVar(&updatePermissions, "permissions", "", "The permissions of the dashboard (e.g. PUBLIC_READ_WRITE, PUBLIC_READ_ONLY, PRIVATE)")
	utils.LogIfError(CmdDashboardUpdate.MarkFlagRequired("guid"))
	utils.LogIfError(CmdDashboardUpdate.MarkFlagRequired("name"))
	utils.LogIfError(CmdDashboardUpdate.MarkFlagRequired("permissions"))
}
