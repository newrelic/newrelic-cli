package dashboard

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/dashboards"
	"github.com/newrelic/newrelic-client-go/v2/pkg/entities"
)

var (
	createAccountID   int
	createName        string
	createDescription string
	createPermissions string
)

var CmdDashboardCreate = &cobra.Command{
	Use:   "create",
	Short: "Create a New Relic dashboard",
	Long:  "Create a New Relic dashboard with the specified name and permissions.",
	Example: `newrelic dashboard create --accountId 12345 --name "My Dashboard" --permissions PUBLIC_READ_WRITE
  newrelic dashboard create --accountId 12345 --name "My Dashboard" --permissions PRIVATE --description "A private dashboard"`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := dashboards.DashboardInput{
			Name:        createName,
			Description: createDescription,
			Permissions: entities.DashboardPermissions(createPermissions),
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
	CmdDashboardCreate.Flags().StringVar(&createPermissions, "permissions", "", "The permissions of the dashboard (e.g. PUBLIC_READ_WRITE, PUBLIC_READ_ONLY, PRIVATE)")
	utils.LogIfError(CmdDashboardCreate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdDashboardCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdDashboardCreate.MarkFlagRequired("permissions"))
}
