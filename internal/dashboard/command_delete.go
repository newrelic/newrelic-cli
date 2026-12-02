package dashboard

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
)

var (
	deleteGUID string
)

var CmdDashboardsDelete = &cobra.Command{
	Use:   "delete",
	Short: "Delete dashboards",
	Long:  `Delete dashboards via the New Relic API.`,
	Example: `# Delete dashboards
newrelic dashboard delete

# Delete with --guid
newrelic dashboard delete --guid value`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Dashboards.DashboardDeleteWithContext(utils.SignalCtx, common.EntityGUID(deleteGUID))
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDashboardsDelete)
	CmdDashboardsDelete.Flags().StringVar(&deleteGUID, "guid", "", "guid")
	utils.LogIfError(CmdDashboardsDelete.MarkFlagRequired("guid"))
}
