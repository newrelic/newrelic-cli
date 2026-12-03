package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID   int
	getConditionID string
)

var CmdAlertsGetNrqlConditionQuery = &cobra.Command{
	Use:   "get-nrql-condition-query",
	Short: "Get alerts",
	Long:  `Get alerts via the New Relic API.`,
	Example: `# Get alerts
newrelic alerts get

# Get with --accountId
newrelic alerts get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Alerts.GetNrqlConditionQueryWithContext(utils.SignalCtx, getAccountID, getConditionID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAlertsGetNrqlConditionQuery)
	CmdAlertsGetNrqlConditionQuery.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	CmdAlertsGetNrqlConditionQuery.Flags().StringVar(&getConditionID, "conditionId", "", "conditionId")
	utils.LogIfError(CmdAlertsGetNrqlConditionQuery.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdAlertsGetNrqlConditionQuery.MarkFlagRequired("conditionId"))
}
