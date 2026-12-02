package alerts

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getMutingRuleAccountID int
	getMutingRuleRuleID    int
)

var CmdGetMutingRule = &cobra.Command{
	Use:     "get-muting-rule",
	Short:   "Get a New Relic alert muting rule",
	Long:    "Get a single New Relic alert muting rule by account ID and rule ID.",
	Example: `newrelic alerts get-muting-rule --accountId 12345 --ruleId 67890`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Alerts.GetMutingRuleWithContext(utils.SignalCtx, getMutingRuleAccountID, getMutingRuleRuleID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdGetMutingRule)
	CmdGetMutingRule.Flags().IntVar(&getMutingRuleAccountID, "accountId", 0, "The account ID of the muting rule")
	CmdGetMutingRule.Flags().IntVar(&getMutingRuleRuleID, "ruleId", 0, "The ID of the muting rule to retrieve")
	utils.LogIfError(CmdGetMutingRule.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdGetMutingRule.MarkFlagRequired("ruleId"))
}
