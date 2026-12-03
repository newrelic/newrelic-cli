package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var getObfuscationExpressionsAccountID int

var CmdLogconfigurationsGetObfuscationExpressions = &cobra.Command{
	Use:   "get-obfuscation-expressions",
	Short: "Get log obfuscation expressions",
	Long:  `Get log obfuscation expressions via the New Relic API.`,
	Example: `newrelic logconfigurations get-obfuscation-expressions --accountId 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.GetObfuscationExpressionsWithContext(utils.SignalCtx, getObfuscationExpressionsAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsGetObfuscationExpressions)
	CmdLogconfigurationsGetObfuscationExpressions.Flags().IntVar(&getObfuscationExpressionsAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdLogconfigurationsGetObfuscationExpressions.MarkFlagRequired("accountId"))
}
