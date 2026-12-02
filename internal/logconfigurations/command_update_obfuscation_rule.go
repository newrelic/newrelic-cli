package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/logconfigurations"
)

var (
	updateObfuscationRuleAccountID   int
	updateObfuscationRuleID          string
	updateObfuscationRuleDescription string
	updateObfuscationRuleEnabled     bool
	updateObfuscationRuleFilter      string
	updateObfuscationRuleName        string
)

var CmdUpdateObfuscationRule = &cobra.Command{
	Use:     "update-obfuscation-rule",
	Short:   "Update a New Relic log obfuscation rule",
	Long:    "Update a New Relic log obfuscation rule for the given account.",
	Example: `newrelic logconfigurations update-obfuscation-rule --accountId 12345 --id abc123 --name my-rule --filter "SELECT * FROM Log" --enabled true`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := logconfigurations.LogConfigurationsUpdateObfuscationRuleInput{
			ID:          updateObfuscationRuleID,
			Description: updateObfuscationRuleDescription,
			Enabled:     updateObfuscationRuleEnabled,
			Filter:      logconfigurations.NRQL(updateObfuscationRuleFilter),
			Name:        updateObfuscationRuleName,
		}

		result, err := client.NRClient.Logconfigurations.LogConfigurationsUpdateObfuscationRuleWithContext(utils.SignalCtx, updateObfuscationRuleAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdateObfuscationRule)

	CmdUpdateObfuscationRule.Flags().IntVar(&updateObfuscationRuleAccountID, "accountId", 0, "The account ID for the obfuscation rule")
	utils.LogIfError(CmdUpdateObfuscationRule.MarkFlagRequired("accountId"))

	CmdUpdateObfuscationRule.Flags().StringVar(&updateObfuscationRuleID, "id", "", "The ID of the obfuscation rule to update")
	utils.LogIfError(CmdUpdateObfuscationRule.MarkFlagRequired("id"))

	CmdUpdateObfuscationRule.Flags().StringVar(&updateObfuscationRuleDescription, "description", "", "A description of the obfuscation rule (optional)")

	CmdUpdateObfuscationRule.Flags().BoolVar(&updateObfuscationRuleEnabled, "enabled", false, "Whether the obfuscation rule is enabled")
	utils.LogIfError(CmdUpdateObfuscationRule.MarkFlagRequired("enabled"))

	CmdUpdateObfuscationRule.Flags().StringVar(&updateObfuscationRuleFilter, "filter", "", "The NRQL filter for the obfuscation rule")
	utils.LogIfError(CmdUpdateObfuscationRule.MarkFlagRequired("filter"))

	CmdUpdateObfuscationRule.Flags().StringVar(&updateObfuscationRuleName, "name", "", "The name of the obfuscation rule")
	utils.LogIfError(CmdUpdateObfuscationRule.MarkFlagRequired("name"))
}
