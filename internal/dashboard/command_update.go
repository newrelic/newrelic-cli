package dashboard

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
	"github.com/newrelic/newrelic-client-go/v2/pkg/dashboards"
	"github.com/newrelic/newrelic-client-go/v2/pkg/entities"
)

var (
	updateGUID          string
	updateName          string
	updateDescription   string
	updatePermissions   string
	updatePagesJSON     string
	updateVariablesJSON string
)

var CmdDashboardUpdate = &cobra.Command{
	Use:   "update",
	Short: "Update a New Relic dashboard",
	Long:  "Update an existing New Relic dashboard with the specified configuration.",
	Example: `newrelic dashboard update --guid MjUyMDUyOHxWSVp8REFTSEJPQVJEfDE2NTQ2OTI --name "My Updated Dashboard" --permissions PUBLIC_READ_WRITE
newrelic dashboard update --guid MjUyMDUyOHxWSVp8REFTSEJPQVJEfDE2NTQ2OTI --name "My Dashboard" --permissions PRIVATE --description "Updated description"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := dashboards.DashboardInput{
			Name:        updateName,
			Description: updateDescription,
			Permissions: entities.DashboardPermissions(updatePermissions),
		}

		if updatePagesJSON != "" {
			var pages []dashboards.DashboardPageInput
			utils.LogIfFatal(json.Unmarshal([]byte(updatePagesJSON), &pages))
			input.Pages = pages
		}

		if updateVariablesJSON != "" {
			var variables []dashboards.DashboardVariableInput
			utils.LogIfFatal(json.Unmarshal([]byte(updateVariablesJSON), &variables))
			input.Variables = variables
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
	CmdDashboardUpdate.Flags().StringVar(&updatePermissions, "permissions", "", "The permissions for the dashboard (e.g. PUBLIC_READ_WRITE, PUBLIC_READ_ONLY, PRIVATE)")
	CmdDashboardUpdate.Flags().StringVar(&updatePagesJSON, "pages", "", "A JSON array of page inputs for the dashboard")
	CmdDashboardUpdate.Flags().StringVar(&updateVariablesJSON, "variables", "", "A JSON array of variable inputs for the dashboard")

	utils.LogIfError(CmdDashboardUpdate.MarkFlagRequired("guid"))
	utils.LogIfError(CmdDashboardUpdate.MarkFlagRequired("name"))
	utils.LogIfError(CmdDashboardUpdate.MarkFlagRequired("permissions"))
}
