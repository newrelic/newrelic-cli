package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	policyAccountID int
	policyId        string
)

var CmdAlertsPolicy = &cobra.Command{
	Use:   "policy",
	Short: "Policy alerts",
	Long:  `Policy alerts via the New Relic API.`,
	Example: `# Policy alerts
newrelic alerts policy

# Policy with --accountId
newrelic alerts policy --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Alerts.QueryPolicyWithContext(utils.SignalCtx, policyAccountID, policyId)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAlertsPolicy)
	CmdAlertsPolicy.Flags().IntVar(&policyAccountID, "accountId", 0, "accountId")
	CmdAlertsPolicy.Flags().StringVar(&policyId, "id", "", "id")
	utils.LogIfError(CmdAlertsPolicy.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdAlertsPolicy.MarkFlagRequired("id"))
}
