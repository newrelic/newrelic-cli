package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	listAccountID int
)

var CmdAlertsListMutingRules = &cobra.Command{
	Use:   "list-muting-rules",
	Short: "List alerts",
	Long:  `List alerts via the New Relic API.`,
	Example: `# List alerts
newrelic alerts list

# List with --accountId
newrelic alerts list --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Alerts.ListMutingRulesWithContext(utils.SignalCtx, listAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAlertsListMutingRules)
	CmdAlertsListMutingRules.Flags().IntVar(&listAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdAlertsListMutingRules.MarkFlagRequired("accountId"))
}
