package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var getObfuscationRulesAccountID int

var CmdLogconfigurationsGetObfuscationRules = &cobra.Command{
	Use:   "get-obfuscation-rules",
	Short: "Get log obfuscation rules",
	Long:  `Get log obfuscation rules via the New Relic API.`,
	Example: `newrelic logconfigurations get-obfuscation-rules --accountId 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.GetObfuscationRulesWithContext(utils.SignalCtx, getObfuscationRulesAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsGetObfuscationRules)
	CmdLogconfigurationsGetObfuscationRules.Flags().IntVar(&getObfuscationRulesAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdLogconfigurationsGetObfuscationRules.MarkFlagRequired("accountId"))
}
