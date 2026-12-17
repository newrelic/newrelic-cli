package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	getAccountID int
)

var CmdLogconfigurationsGetObfuscationExpressions = &cobra.Command{
	Use:   "get-obfuscation-expressions",
	Short: "Get logconfigurations",
	Long: `Get logconfigurations via the New Relic API.`,
	Example: `# Get logconfigurations
newrelic logconfigurations get

# Get with --accountId
newrelic logconfigurations get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.GetObfuscationExpressionsWithContext(utils.SignalCtx, getAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsGetObfuscationExpressions)
	CmdLogconfigurationsGetObfuscationExpressions.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdLogconfigurationsGetObfuscationExpressions.MarkFlagRequired("accountId"))
}
