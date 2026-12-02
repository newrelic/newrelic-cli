package dashboard

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/dashboards"
	"github.com/newrelic/newrelic-client-go/v2/pkg/entities"
)

var (
	createAccountID     int
	createName          string
	createDescription   string
	createPermissions   string
	createPagesJSON     string
	createVariablesJSON string
)

var CmdDashboardCreate = &cobra.Command{
	Use:   "create",
	Short: "Create a New Relic dashboard",
	Long:  "Create a New Relic dashboard with the specified configuration.",
	Example: `newrelic dashboard create --accountId 12345 --name "My Dashboard" --permissions PUBLIC_READ_WRITE
newrelic dashboard create --accountId 12345 --name "My Dashboard" --permissions PUBLIC_READ_ONLY --description "A sample dashboard"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := dashboards.DashboardInput{
			Name:        createName,
			Description: createDescription,
			Permissions: entities.DashboardPermissions(createPermissions),
		}

		if createPagesJSON != "" {
			var pages []dashboards.DashboardPageInput
			utils.LogIfFatal(json.Unmarshal([]byte(createPagesJSON), &pages))
			input.Pages = pages
		}

		if createVariablesJSON != "" {
			var variables []dashboards.DashboardVariableInput
			utils.LogIfFatal(json.Unmarshal([]byte(createVariablesJSON), &variables))
			input.Variables = variables
		}

		result, err := client.NRClient.Dashboards.DashboardCreateWithContext(utils.SignalCtx, createAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDashboardCreate)

	CmdDashboardCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID where the dashboard will be created")
	CmdDashboardCreate.Flags().StringVar(&createName, "name", "", "The name of the dashboard")
	CmdDashboardCreate.Flags().StringVar(&createDescription, "description", "", "The description of the dashboard")
	CmdDashboardCreate.Flags().StringVar(&createPermissions, "permissions", "", "The permissions for the dashboard (e.g. PUBLIC_READ_WRITE, PUBLIC_READ_ONLY, PRIVATE)")
	CmdDashboardCreate.Flags().StringVar(&createPagesJSON, "pages", "", "A JSON array of page inputs for the dashboard")
	CmdDashboardCreate.Flags().StringVar(&createVariablesJSON, "variables", "", "A JSON array of variable inputs for the dashboard")

	utils.LogIfError(CmdDashboardCreate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdDashboardCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdDashboardCreate.MarkFlagRequired("permissions"))
}
