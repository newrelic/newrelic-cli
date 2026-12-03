package logconfigurations

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var getParsingRulesAccountID int

var CmdLogconfigurationsGetParsingRules = &cobra.Command{
	Use:   "get-parsing-rules",
	Short: "Get log parsing rules",
	Long:  `Get log parsing rules via the New Relic API.`,
	Example: `newrelic logconfigurations get-parsing-rules --accountId 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Logconfigurations.GetParsingRulesWithContext(utils.SignalCtx, getParsingRulesAccountID)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdLogconfigurationsGetParsingRules)
	CmdLogconfigurationsGetParsingRules.Flags().IntVar(&getParsingRulesAccountID, "accountId", 0, "accountId")
	utils.LogIfError(CmdLogconfigurationsGetParsingRules.MarkFlagRequired("accountId"))
}
