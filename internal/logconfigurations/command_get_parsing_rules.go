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

var CmdLogconfigurationsGetParsingRules = &cobra.Command{
	Use:   "get-parsing-rules",
	Short: "Get logconfigurations",
	Long: `Get logconfigurations via the New Relic API.`,
	Example: `# Get logconfigurations
newrelic logconfigurations get

# Get with --accountId
newrelic logconfigurations get --accountId 123`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.GetParsingRulesWithContext(utils.SignalCtx, getAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsGetParsingRules)
	CmdLogconfigurationsGetParsingRules.Flags().IntVar(&getAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdLogconfigurationsGetParsingRules.MarkFlagRequired("accountId"))
}
