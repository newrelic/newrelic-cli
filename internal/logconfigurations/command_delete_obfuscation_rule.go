package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteObfuscationRuleAccountID int
	deleteObfuscationRuleID        string
)

var CmdLogconfigurationsDeleteObfuscationRule = &cobra.Command{
	Use:   "delete-obfuscation-rule",
	Short: "Delete a log obfuscation rule",
	Long:  `Delete a log obfuscation rule via the New Relic API.`,
	Example: `newrelic logconfigurations delete-obfuscation-rule --accountId 12345 --id abc123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.LogConfigurationsDeleteObfuscationRuleWithContext(utils.SignalCtx, deleteObfuscationRuleAccountID, deleteObfuscationRuleID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsDeleteObfuscationRule)
	CmdLogconfigurationsDeleteObfuscationRule.Flags().IntVar(&deleteObfuscationRuleAccountID, "accountId", 0, "accountId")
	CmdLogconfigurationsDeleteObfuscationRule.Flags().StringVar(&deleteObfuscationRuleID, "id", "", "id")
	utils.LogIfError(CmdLogconfigurationsDeleteObfuscationRule.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdLogconfigurationsDeleteObfuscationRule.MarkFlagRequired("id"))
}
